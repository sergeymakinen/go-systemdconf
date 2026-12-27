// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// SysupdateComponentFile represents sysupdate.component — Definition Files for Update Components
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.component.html for details).
type SysupdateComponentFile struct {
	systemdconf.File

	Component SysupdateComponentComponentSection // general properties of this component
}

// SysupdateComponentComponentSection represents general properties of this component
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.component.html#%5BComponent%5D%20Section%20Options for details).
type SysupdateComponentComponentSection struct {
	systemdconf.Section

	// A short human-readable description of this component. This may be used as a label for this component, so the string should
	// meaningfully identify the component among the components available on the system.
	//
	// Added in version 262.
	Description systemdconf.Value

	// One or more user-presentable URLs to documentation about this component. This setting may be specified more than once.
	// If the empty string is assigned to this option, the list is reset, and all prior assignments have no effect. It supports specifier
	// expansion; see below for details on supported specifiers.
	//
	// Added in version 262.
	Documentation systemdconf.Value

	// Whether or not this component is enabled. If unspecified, the component is enabled by default. When disabled, systemd-sysupdate
	// refuses to download or install new versions of this component, but continues to consider its transfers while vacuuming
	// and in other situations where it needs to determine ownership over previously downloaded system resources.
	//
	// Added in version 262.
	Enabled systemdconf.Value

	// Controls what to do after an update of this component has been installed successfully, when multiple components are updated
	// in one go (i.e. when systemd-sysupdate update is invoked with --component-all). Takes one of "continue" or "restart".
	// If "continue", the update logic proceeds with the next component. If "restart", the remaining components are skipped
	// and the current update iteration is finished early, so that the next iteration starts from the beginning, re-reading all
	// definition files. This is useful for components that make new transfer files (or components) available, which should
	// be processed before any other components are updated. Note that the next iteration is only started if the --loop= switch
	// permits it, see systemd-sysupdate for details. Defaults to "continue".
	//
	// Added in version 263.
	SuccessAction systemdconf.Value

	// Controls what to do if updating this component failed, when multiple components are updated in one go (i.e. when systemd-sysupdate
	// update is invoked with --component-all). Takes one of "continue" or "fail". If "continue", the failure is logged, and
	// the update logic proceeds with the next component (and possibly further update iterations, see --loop=), but the tool
	// returns the first error encountered once it is done. If "fail", the remaining components are skipped and the tool fails
	// immediately. Defaults to "continue".
	//
	// Added in version 263.
	FailureAction systemdconf.Value

	// Specifies the minimum resp. maximum version to permit for all transfers of this component, with the same semantics as the
	// settings of the same name in the [Transfer] section of sysupdate.transfer: versions older than MinVersion= are considered
	// obsolete, versions newer than MaxVersion= are considered too new, and neither are selected for updating. If a transfer
	// of the component specifies its own bounds, the more restrictive one applies. Both settings support specifier expansion.
	//
	// Added in version 263.
	MinVersion systemdconf.Value

	// Specifies the minimum resp. maximum version to permit for all transfers of this component, with the same semantics as the
	// settings of the same name in the [Transfer] section of sysupdate.transfer: versions older than MinVersion= are considered
	// obsolete, versions newer than MaxVersion= are considered too new, and neither are selected for updating. If a transfer
	// of the component specifies its own bounds, the more restrictive one applies. Both settings support specifier expansion.
	//
	// Added in version 263.
	MaxVersion systemdconf.Value

	// Takes one or more version strings to mark as "protected" for all transfers of this component, with the same semantics as
	// the setting of the same name in the [Transfer] section of sysupdate.transfer: protected versions are never removed while
	// making room for new versions. Versions listed here are added to those a transfer protects on its own. This setting supports
	// specifier expansion.
	//
	// Added in version 263.
	ProtectVersion systemdconf.Value

	// Takes a boolean argument. If true, this component is suggested for enablement, if false it is not. This does not enable the
	// component on its own, but is a hint surfaced by the update tools (for example via the --component-suggested switch of systemd-sysupdate)
	// so that the system administrator or higher-level tooling may act on it.
	//
	// If this setting is not specified, the SuggestOn…= conditions described below are evaluated instead to determine whether
	// the component is suggested. If neither this setting nor any SuggestOn…= condition is specified, the component is not suggested.
	//
	// Added in version 262.
	Suggest systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnArchitecture systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnFirmware systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnVirtualization systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnHost systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnFraction systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnKernelCommandLine systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnVersion systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnCredential systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnSecurity systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnOSRelease systemdconf.Value

	// Suggest this component for enablement depending on system properties. These settings take the same arguments and implement
	// the same semantics — including the leading "!" for negation — as the identically-named ConditionArchitecture=, ConditionFirmware=,
	// ConditionVirtualization=, ConditionHost=, ConditionFraction=, ConditionKernelCommandLine=, ConditionVersion=,
	// ConditionCredential=, ConditionSecurity=, ConditionOSRelease= and ConditionMachineTag= settings for unit files,
	// which are documented in systemd.unit. The component is suggested if all specified conditions apply. As with the Condition…=
	// settings, assigning an empty string to one of these resets the list.
	//
	// These conditions are only evaluated if Suggest= is not specified.
	//
	// Added in version 262.
	SuggestOnMachineTag systemdconf.Value
}
