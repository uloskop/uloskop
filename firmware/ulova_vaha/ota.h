// Updates over Wi-Fi from the server the scale uploads to. The new version goes to the free
// app partition; the old one stays there until the new one has measured and uploaded once.
#pragma once
#include <Arduino.h>

// Installs a newer signed version and restarts. Returns only when nothing was installed, with
// the reason. force = also a version that has already failed here three times.
String otaUpdate(bool force, bool scaleOk);
bool otaPending();                  // first start of a new version that is not confirmed yet
void otaStartTrial();               // a new version that hangs is restarted, which brings the old one back
void otaFinishTrial(bool uploaded, bool scaleOk);  // keeps this version, or restarts into the previous one
