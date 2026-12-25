#include "ota.h"
#include "config.h"
#include "net.h"
#include "ota_key.h"
#include <Preferences.h>
#include <Update.h>
#include <HTTPClient.h>
#include <WiFiClientSecure.h>
#include <esp_ota_ops.h>
#include <esp_timer.h>
#include <mbedtls/pk.h>
#include <mbedtls/sha256.h>

static const char *NS = "ota";
static const uint8_t MAX_TRIES = 3;
static const uint32_t TRIAL_S = 240;

// Tells the Arduino core not to confirm a new version by itself at start
extern "C" bool verifyRollbackLater() { return true; }

struct Release {
  char version[16];
  unsigned size;
  char sha256[65];
  char sig[161];
};

static long versionNumber(const char *v) {
  unsigned a, b, c;
  char end;
  if (sscanf(v, "%u.%u.%u%c", &a, &b, &c, &end) != 3 || a > 99 || b > 999 || c > 999) return -1;
  return a * 1000000L + b * 1000L + c;
}

static String toHex(const uint8_t *d, size_t n) {
  String s;
  char b[3];
  for (size_t i = 0; i < n; i++) { snprintf(b, sizeof(b), "%02x", d[i]); s += b; }
  return s;
}

static bool signatureOk(const Release &r) {
  uint8_t sig[80];
  size_t len = strlen(r.sig);
  if (len % 2 || len / 2 > sizeof(sig)) return false;
  for (size_t i = 0; i < len; i++) if (!isxdigit((uint8_t)r.sig[i])) return false;
  for (size_t i = 0; i < len / 2; i++) {
    char b[3] = {r.sig[2 * i], r.sig[2 * i + 1], 0};
    sig[i] = (uint8_t)strtoul(b, nullptr, 16);
  }
  // the version is signed too, so an old signed release cannot pass for a new one
  String msg = String("uloskop-ota\n") + r.version + "\n" + r.size + "\n" + r.sha256 + "\n";
  uint8_t hash[32];
  mbedtls_sha256((const uint8_t *)msg.c_str(), msg.length(), hash, 0);
  mbedtls_pk_context pk;
  mbedtls_pk_init(&pk);
  bool ok = mbedtls_pk_parse_public_key(&pk, (const uint8_t *)OTA_PUBLIC_KEY, sizeof(OTA_PUBLIC_KEY)) == 0 &&
            mbedtls_pk_verify(&pk, MBEDTLS_MD_SHA256, hash, sizeof(hash), sig, len / 2) == 0;
  mbedtls_pk_free(&pk);
  return ok;
}

static String baseUrl() {
  int host = cfg.url.indexOf("://") + 3;
  int path = cfg.url.indexOf('/', host);
  return (path < 0 ? cfg.url : cfg.url.substring(0, path)) + "/flash/ota/";
}

static bool fetchRelease(Release &r) {
  HTTPClient http;
  WiFiClientSecure secure;
  WiFiClient plain;
  if (!httpBegin(http, secure, plain, baseUrl() + "release.txt")) return false;
  bool ok = http.GET() == 200 && http.getSize() > 0 && http.getSize() < 400;
  String s = ok ? http.getString() : String();
  http.end();
  return ok && sscanf(s.c_str(), "%15s %u %64s %160s", r.version, &r.size, r.sha256, r.sig) == 4;
}

static String install(const Release &r) {
  HTTPClient http;
  WiFiClientSecure secure;
  WiFiClient plain;
  if (!httpBegin(http, secure, plain, baseUrl() + "firmware.bin?v=" + r.version)) return "adresa";
  int code = http.GET();
  if (code != 200 || http.getSize() != (int)r.size) { http.end(); return "server " + String(code); }
  if (!Update.begin(r.size)) { http.end(); return Update.errorString(); }
  mbedtls_sha256_context sha;
  mbedtls_sha256_init(&sha);
  mbedtls_sha256_starts(&sha, 0);
  static uint8_t buf[2048];
  WiFiClient *in = http.getStreamPtr();
  size_t got = 0;
  uint32_t start = millis(), last = start;
  while (got < r.size && millis() - last < 15000 && millis() - start < 300000) {
    int n = in->read(buf, min(sizeof(buf), (size_t)r.size - got));
    if (n > 0) {
      mbedtls_sha256_update(&sha, buf, n);
      if (Update.write(buf, n) != (size_t)n) break;
      got += n;
      last = millis();
    } else if (!http.connected()) break;
    else delay(5);
  }
  http.end();
  uint8_t hash[32];
  mbedtls_sha256_finish(&sha, hash);
  mbedtls_sha256_free(&sha);
  if (got != r.size) { Update.abort(); return "stahovani preruseno, " + String(got) + " z " + String(r.size) + " B"; }
  if (toHex(hash, sizeof(hash)) != r.sha256) { Update.abort(); return "soubor je poskozeny"; }
  if (!Update.end()) return Update.errorString();
  return "";
}

String otaUpdate(bool force, bool scaleOk) {
  Release r;
  if (!fetchRelease(r)) return "server nenabizi aktualizace";
  if (versionNumber(r.version) <= versionNumber(FW_VERSION)) return "nejnovejsi verze " FW_VERSION;
  if (!signatureOk(r)) return "neplatny podpis";
  Preferences p;
  p.begin(NS, false);
  uint8_t tries = p.getString("ver", "") == r.version ? p.getUChar("tries", 0) : 0;
  p.end();
  if (tries >= MAX_TRIES && !force) return String("verze ") + r.version + " tu uz trikrat selhala";
  String err = install(r);
  if (err.length()) return err;
  p.begin(NS, false);
  p.putString("ver", r.version);
  p.putUChar("tries", tries + 1);
  p.putBool("scale", scaleOk);
  p.end();
  ESP.restart();
  return "";
}

bool otaPending() {
  esp_ota_img_states_t s;
  return esp_ota_get_state_partition(esp_ota_get_running_partition(), &s) == ESP_OK && s == ESP_OTA_IMG_PENDING_VERIFY;
}

void otaStartTrial() {
  static esp_timer_handle_t timer;
  esp_timer_create_args_t a = {};
  a.callback = [](void *) { esp_restart(); };  // still unconfirmed, so the bootloader starts the old version
  a.name = "ota";
  if (esp_timer_create(&a, &timer) != ESP_OK || esp_timer_start_once(timer, TRIAL_S * 1000000ULL) != ESP_OK)
    esp_ota_mark_app_invalid_rollback_and_reboot();
}

void otaFinishTrial(bool uploaded, bool scaleOk) {
  Preferences p;
  p.begin(NS, true);
  bool scaleBefore = p.getBool("scale", false);
  p.end();
  if (uploaded && (scaleOk || !scaleBefore)) esp_ota_mark_app_valid_cancel_rollback();
  else esp_ota_mark_app_invalid_rollback_and_reboot();
}
