#include "net.h"
#include "config.h"
#include "roots.h"
#include <WiFi.h>
#include <esp_eap_client.h>

static volatile int lastReason = 0;

bool wifiConnect(uint32_t timeoutMs) {
  static bool hooked = false;
  if (!hooked) {
    WiFi.onEvent([](WiFiEvent_t, WiFiEventInfo_t info) { lastReason = info.wifi_sta_disconnected.reason; },
                 ARDUINO_EVENT_WIFI_STA_DISCONNECTED);
    hooked = true;
  }
  lastReason = 0;
  WiFi.persistent(false);
  WiFi.mode(WIFI_STA);
  WiFi.setAutoReconnect(false);
  if (cfg.eapUser.length()) {
    // without this any server with a certificate from the same CA would be accepted
    if (eapIncomplete() || esp_eap_client_set_domain_name(cfg.eapDomain.c_str()) != ESP_OK) return false;
    const String &identity = cfg.eapIdentity.length() ? cfg.eapIdentity : cfg.eapUser;
    WiFi.begin(cfg.ssid.c_str(), WPA2_AUTH_PEAP, identity.c_str(), cfg.eapUser.c_str(), cfg.eapPass.c_str(),
               cfg.eapCa.length() ? cfg.eapCa.c_str() : NULL);
  } else {
    WiFi.begin(cfg.ssid.c_str(), cfg.pass.length() ? cfg.pass.c_str() : NULL);
  }
  uint32_t start = millis();
  while (WiFi.status() != WL_CONNECTED && millis() - start < timeoutMs) delay(50);
  return WiFi.status() == WL_CONNECTED;
}

void wifiOff() {
  WiFi.disconnect(true, false);
  WiFi.mode(WIFI_OFF);
}

int wifiRssi() {
  return WiFi.status() == WL_CONNECTED ? WiFi.RSSI() : 0;
}

bool httpBegin(HTTPClient &http, WiFiClientSecure &secure, WiFiClient &plain, const String &url) {
  http.setTimeout(15000);
  bool insecure = cfg.tls == "insecure";
  if (!url.startsWith("https://")) return insecure && http.begin(plain, url);
  if (insecure) secure.setInsecure();
  else secure.setCACert(ROOT_CA_PEM);
  return http.begin(secure, url);
}

// The answer is only shown to people, so a long or slow one is cut.
static String readShort(HTTPClient &http) {
  String s;
  WiFiClient *in = http.getStreamPtr();
  int left = http.getSize() < 0 ? 300 : min(http.getSize(), 300);
  uint32_t start = millis();
  while (in && left > 0 && millis() - start < 5000) {
    int c = in->read();
    if (c >= 0) { s += (char)c; left--; }
    else if (!in->connected()) break;
    else delay(5);
  }
  return s;
}

int httpPostJson(const String &body, String *response) {
  HTTPClient http;
  WiFiClientSecure secure;
  WiFiClient plain;
  if (!httpBegin(http, secure, plain, cfg.url)) {
    if (response) *response = "adresa bez https je povolena jen s tls insecure";
    return -100;
  }
  http.addHeader("Content-Type", "application/json");
  http.addHeader("Authorization", "Bearer " + cfg.token);
  int code = http.POST(body);
  if (response) *response = code > 0 ? readShort(http) : http.errorToString(code);
  // closed here, because end() would first read everything the server still sends
  secure.stop();
  plain.stop();
  http.end();
  return code;
}

int wifiLastReason() {
  return lastReason;
}

// Lists visible networks; the ESP32-C3 only sees 2.4 GHz.
void wifiScan(Print &p) {
  static const char *AUTH[] = {"otevrena", "WEP", "WPA", "WPA2", "WPA/WPA2", "WPA2-Enterprise", "WPA3", "WPA2/WPA3", "WAPI", "OWE", "WPA3-Enterprise"};
  WiFi.mode(WIFI_STA);
  int n = WiFi.scanNetworks();
  for (int i = 0; i < n; i++) {
    int a = WiFi.encryptionType(i);
    p.printf("  %-32s %4d dBm  kanal %2d  %s\n", printable(WiFi.SSID(i)).c_str(), WiFi.RSSI(i), WiFi.channel(i),
             a < (int)(sizeof(AUTH) / sizeof(AUTH[0])) ? AUTH[a] : "?");
  }
  p.printf("@scan {\"count\":%d}\n", n < 0 ? 0 : n);
  WiFi.scanDelete();
  wifiOff();
}

String wifiIp() {
  return WiFi.localIP().toString();
}
