package systray

// Package: systray
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/common"
	"OpenLinkHub/src/dashboard"
	"OpenLinkHub/src/devices"
	"OpenLinkHub/src/stats"
	"OpenLinkHub/src/temperatures"
	"reflect"
)

type Systray struct {
	CpuTemp string         `json:"cpu_temp"`
	GpuTemp string         `json:"gpu_temp"`
	Battery interface{}    `json:"battery"`
	Dpi     map[string]int `json:"dpi"`
}

// Get will return base stats used in /api/systray call from external systray application
func Get() interface{} {
	cpuTempRaw, gpuTempRaw := temperatures.GetCpuTemperature(), temperatures.GetGpuTemperature()
	dash := dashboard.GetDashboard()
	systray := Systray{
		CpuTemp: dash.TemperatureToString(cpuTempRaw),
		GpuTemp: dash.TemperatureToString(gpuTempRaw),
		Battery: stats.GetBatteryStats(),
		Dpi:     getMouseDpi(),
	}
	return systray
}

func getMouseDpi() map[string]int {
	out := make(map[string]int)
	for _, dev := range devices.GetDevices() {
		if dev.DeviceType == common.DeviceTypeMouse {
			dpiVal := getDpiFromInstance(dev.Instance)
			if dpiVal > 0 {
				out[dev.Product] = dpiVal
			}
		}
	}
	return out
}

func getDpiFromInstance(instance interface{}) int {
	if instance == nil {
		return 0
	}
	val := reflect.ValueOf(instance)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return 0
	}

	// Read SniperMode
	sniperMode := false
	sniperField := val.FieldByName("SniperMode")
	if sniperField.IsValid() && sniperField.Kind() == reflect.Bool {
		sniperMode = sniperField.Bool()
	}

	devProfileField := val.FieldByName("DeviceProfile")
	if !devProfileField.IsValid() || devProfileField.Kind() != reflect.Ptr || devProfileField.IsNil() {
		return 0
	}
	devProfile := devProfileField.Elem()

	// If SniperMode is active, find the sniper profile value
	if sniperMode {
		profilesField := devProfile.FieldByName("Profiles")
		if profilesField.IsValid() && profilesField.Kind() == reflect.Map {
			for _, key := range profilesField.MapKeys() {
				profileVal := profilesField.MapIndex(key)
				sField := profileVal.FieldByName("Sniper")
				if sField.IsValid() && sField.Kind() == reflect.Bool && sField.Bool() {
					valField := profileVal.FieldByName("Value")
					if valField.IsValid() {
						return int(valField.Uint())
					}
				}
			}
		}
	}

	// Otherwise, get Profiles[Profile]
	profileIdxField := devProfile.FieldByName("Profile")
	profilesField := devProfile.FieldByName("Profiles")
	if profileIdxField.IsValid() && profilesField.IsValid() && profilesField.Kind() == reflect.Map {
		profileVal := profilesField.MapIndex(profileIdxField)
		if profileVal.IsValid() {
			valField := profileVal.FieldByName("Value")
			if valField.IsValid() {
				return int(valField.Uint())
			}
		}
	}

	return 0
}
