// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// SysextFile represents sysext.conf, confext.conf, sysext.conf.d, confext.conf.d — Configuration files for systemd-sysext
// (see https://www.freedesktop.org/software/systemd/man/sysext.conf.html for details).
type SysextFile struct {
	systemdconf.File

	SysExt  SysextSysExtSection  // behavior of systemd-sysext, only used in sysext.conf
	ConfExt SysextConfExtSection // behavior of systemd-confext, only used in confext.conf
}

// SysextSysExtSection represents behavior of systemd-sysext, only used in sysext.conf
// (see https://www.freedesktop.org/software/systemd/man/sysext.conf.html#Options for details).
type SysextSysExtSection struct {
	systemdconf.Section

	// Set the mutable mode for system extensions. Takes one of "no", "yes", "auto", "import", "ephemeral", or "ephemeral-import".
	// For details about the modes, see the --mutable= option in systemd-sysext. Defaults to "no".
	//
	// Added in version 259.
	Mutable systemdconf.Value

	// Set the image policy. Takes an image policy string as argument, as per systemd.image-policy. For details, see the --image-policy=
	// option in systemd-sysext.
	//
	// Added in version 259.
	ImagePolicy systemdconf.Value
}

// SysextConfExtSection represents behavior of systemd-confext, only used in confext.conf
// (see https://www.freedesktop.org/software/systemd/man/sysext.conf.html#Options for details).
type SysextConfExtSection struct {
	systemdconf.Section

	// Set the mutable mode for system extensions. Takes one of "no", "yes", "auto", "import", "ephemeral", or "ephemeral-import".
	// For details about the modes, see the --mutable= option in systemd-sysext. Defaults to "no".
	//
	// Added in version 259.
	Mutable systemdconf.Value

	// Set the image policy. Takes an image policy string as argument, as per systemd.image-policy. For details, see the --image-policy=
	// option in systemd-sysext.
	//
	// Added in version 259.
	ImagePolicy systemdconf.Value
}
