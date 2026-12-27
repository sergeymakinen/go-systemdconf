// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// SysupdateFeaturesFile represents sysupdate.feature — Definition Files for Optional Features
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.feature.html for details).
type SysupdateFeaturesFile struct {
	systemdconf.File

	Feature SysupdateFeaturesFeatureSection // general properties of this feature
}

// SysupdateFeaturesFeatureSection represents general properties of this feature
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.feature.html#%5BFeature%5D%20Section%20Options for details).
type SysupdateFeaturesFeatureSection struct {
	systemdconf.Section

	// A short human-readable description of this feature. This may be used as a label for this feature, so the string should meaningfully
	// identify the feature among the features available in sysupdate.d/.
	//
	// Added in version 257.
	Description systemdconf.Value

	// One or more user-presentable URLs to documentation about this feature. This setting may be specified more than once. If
	// the empty string is assigned to this option, the list is reset, and all prior assignments have no effect. It supports specifier
	// expansion; see below for details on supported specifiers.
	//
	// Support for specifying this setting more than once was added in version 262.
	//
	// Added in version 257.
	Documentation systemdconf.Value

	// A URL to an AppStream catalog XML file. This may be used by software centers (such as GNOME Software or KDE Discover) to present
	// rich metadata about this feature. This includes display names, changelogs, icons, and more. This setting supports specifier
	// expansion; see below for details on supported specifiers.
	//
	// Added in version 257.
	AppStream systemdconf.Value

	// Whether or not this feature is enabled. If unspecified, the feature is disabled by default.
	//
	// Added in version 257.
	Enabled systemdconf.Value

	// Takes a boolean argument. If true, this feature is suggested for enablement, if false it is not. This does not enable the
	// feature on its own, but is a hint surfaced by the update tools (for example via the --feature-suggested switch of systemd-sysupdate)
	// so that the system administrator or higher-level tooling may act on it.
	//
	// If this setting is not specified, the SuggestOn…= conditions described below are evaluated instead to determine whether
	// the feature is suggested. If neither this setting nor any SuggestOn…= condition is specified, the feature is not suggested.
	//
	// Added in version 262.
	Suggest systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnArchitecture systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnFirmware systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnVirtualization systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnHost systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnFraction systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnKernelCommandLine systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnVersion systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnCredential systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnSecurity systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnOSRelease systemdconf.Value

	// Suggest this feature for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The feature is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnMachineTag systemdconf.Value
}
