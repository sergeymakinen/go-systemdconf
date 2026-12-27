// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// JournalRemoteFile represents journal-remote.conf, journal-remote.conf.d — Configuration files for the service accepting remote journal uploads
// (see https://www.freedesktop.org/software/systemd/man/journal-remote.conf.html for details).
type JournalRemoteFile struct {
	systemdconf.File

	Remote JournalRemoteRemoteSection // parameters of systemd-journal-remote.service
}

// JournalRemoteRemoteSection represents parameters of systemd-journal-remote.service
// (see https://www.freedesktop.org/software/systemd/man/journal-remote.conf.html#Options for details).
type JournalRemoteRemoteSection struct {
	systemdconf.Section

	// Periodically sign the data in the journal using Forward Secure Sealing.
	//
	// Added in version 229.
	Seal systemdconf.Value

	// One of "host" or "none".
	//
	// Added in version 220.
	SplitMode systemdconf.Value

	// SSL key in PEM format.
	//
	// Added in version 220.
	ServerKeyFile systemdconf.Value

	// SSL certificate in PEM format.
	//
	// Added in version 220.
	ServerCertificateFile systemdconf.Value

	// SSL CA certificate.
	//
	// Added in version 220.
	TrustedCertificateFile systemdconf.Value

	// Takes a boolean. If enabled, records the verified HTTPS client's full certificate subject in _REMOTE_CERTIFICATE_SUBJECT=.
	// All incoming copies of this field are removed, including from non-HTTPS inputs and imported files. Without a verified
	// client certificate, the field is omitted. Certificate verification and connection acceptance are unchanged. Defaults
	// to no, leaving incoming fields unchanged.
	//
	// Added in version 263.
	AddClientCertificateSubject systemdconf.Value

	// These are analogous to SystemMaxUse=, SystemKeepFree=, SystemMaxFileSize= and SystemMaxFiles= in journald.conf.
	//
	// MaxUse= controls how much disk space the systemd-journal-remote may use up at most. KeepFree= controls how much disk space
	// systemd-journal-remote shall leave free for other uses. systemd-journal-remote will respect both limits and use the
	// smaller of the two values.
	//
	// MaxFiles= controls how many individual journal files to keep at most. Note that only archived files are deleted to reduce
	// the number of files until this limit is reached; active files will stay around. This means that, in effect, there might still
	// be more journal files around in total than this limit after a vacuuming operation is complete.
	//
	// Added in version 253.
	MaxUse systemdconf.Value

	// These are analogous to SystemMaxUse=, SystemKeepFree=, SystemMaxFileSize= and SystemMaxFiles= in journald.conf.
	//
	// MaxUse= controls how much disk space the systemd-journal-remote may use up at most. KeepFree= controls how much disk space
	// systemd-journal-remote shall leave free for other uses. systemd-journal-remote will respect both limits and use the
	// smaller of the two values.
	//
	// MaxFiles= controls how many individual journal files to keep at most. Note that only archived files are deleted to reduce
	// the number of files until this limit is reached; active files will stay around. This means that, in effect, there might still
	// be more journal files around in total than this limit after a vacuuming operation is complete.
	//
	// Added in version 253.
	KeepFree systemdconf.Value

	// These are analogous to SystemMaxUse=, SystemKeepFree=, SystemMaxFileSize= and SystemMaxFiles= in journald.conf.
	//
	// MaxUse= controls how much disk space the systemd-journal-remote may use up at most. KeepFree= controls how much disk space
	// systemd-journal-remote shall leave free for other uses. systemd-journal-remote will respect both limits and use the
	// smaller of the two values.
	//
	// MaxFiles= controls how many individual journal files to keep at most. Note that only archived files are deleted to reduce
	// the number of files until this limit is reached; active files will stay around. This means that, in effect, there might still
	// be more journal files around in total than this limit after a vacuuming operation is complete.
	//
	// Added in version 253.
	MaxFileSize systemdconf.Value

	// These are analogous to SystemMaxUse=, SystemKeepFree=, SystemMaxFileSize= and SystemMaxFiles= in journald.conf.
	//
	// MaxUse= controls how much disk space the systemd-journal-remote may use up at most. KeepFree= controls how much disk space
	// systemd-journal-remote shall leave free for other uses. systemd-journal-remote will respect both limits and use the
	// smaller of the two values.
	//
	// MaxFiles= controls how many individual journal files to keep at most. Note that only archived files are deleted to reduce
	// the number of files until this limit is reached; active files will stay around. This means that, in effect, there might still
	// be more journal files around in total than this limit after a vacuuming operation is complete.
	//
	// Added in version 253.
	MaxFiles systemdconf.Value

	// Configurs acceptable compression algorithms to be announced through "Accept-Encoding" HTTP header. The header suggests
	// systemd-journal-upload to compress data to be sent. Takes a space separated list of compression algorithms, or "no".
	// Supported algorithms are "zstd", "xz", or "lz4". When a list of algorithms is specified, "Accept-Encoding" header will
	// be constructed with priorities based on the order of the algorithms in the list. When "no", "Accept-Encoding" header will
	// not be sent. This option can be specified multiple times. If an empty string is assigned, then all the previous assignments
	// are cleared. Defaults to unset and all supported compression algorithms will be listed in the header.
	//
	// Example:
	//
	// 	Compression=zstd lz4
	//
	// Added in version 258.
	Compression systemdconf.Value
}
