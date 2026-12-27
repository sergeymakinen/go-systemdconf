// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// ReportGeoIPFile represents report-geoip.conf, report-geoip.conf.d — GeoIP report metrics configuration file
// (see https://www.freedesktop.org/software/systemd/man/report-geoip.conf.html for details).
type ReportGeoIPFile struct {
	systemdconf.File

	GeoIP ReportGeoIPGeoIPSection // behavior of systemd-report-geoip@.service, a metrics source for systemd-report
}

// ReportGeoIPGeoIPSection represents behavior of systemd-report-geoip@.service, a metrics source for systemd-report
// (see https://www.freedesktop.org/software/systemd/man/report-geoip.conf.html#Options for details).
type ReportGeoIPGeoIPSection struct {
	systemdconf.Section

	// The HTTP or HTTPS URL of the geolocation web service to query. The service must answer a GET request with a JSON object in the
	// format of the reallyfreegeoip.org service, describing the location of the address the request originates from. The field
	// names used by ipinfo.io (i.e. "country", "region", "continent" in place of "country_name", "region_name", "continent_name")
	// are understood too. Fields the service does not provide are not reported. If assigned the empty string, the default is restored.
	// The default is chosen at compile time.
	//
	// Added in version 263.
	Endpoint systemdconf.Value

	// Controls how often the geolocation data is refreshed from the endpoint, at most. Takes a time span, see systemd.time for
	// details. The acquired data is cached locally, and the endpoint is only contacted again once the cached data is older than
	// the specified time. If set to zero, the endpoint is contacted on every request. If set to "infinity", the endpoint is contacted
	// only once, and the cached data is used from then on. Defaults to "30min".
	//
	// Added in version 263.
	RefreshSec systemdconf.Value
}
