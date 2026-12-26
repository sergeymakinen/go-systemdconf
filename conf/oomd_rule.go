// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// OomdRuleFile represents *.oomrule — Ruleset files of systemd-oomd
// (see https://www.freedesktop.org/software/systemd/man/oomd.conf.html for details).
type OomdRuleFile struct {
	systemdconf.File

	Rule OomdRuleRuleSection // conditions and action of a systemd-oomd ruleset
}

// OomdRuleRuleSection represents conditions and action of a systemd-oomd ruleset
// (see https://www.freedesktop.org/software/systemd/man/oomd.conf.html#OOM%20Rulesets for details).
type OomdRuleRuleSection struct {
	systemdconf.Section

	// Sets the memory pressure threshold above which the rule's action will be triggered. The memory pressure represents the
	// fraction of time in a 10 second window in which all tasks in the control group were delayed (PSI "full avg10"). Takes a value
	// specified in percent (when suffixed with "%"), permille ("‰") or permyriad ("‱"), between 0% and 100%, inclusive. If unset,
	// this condition is not evaluated. A value of "100%" can never be exceeded and is therefore rejected with a warning; a value
	// of "0%" makes the condition true on any observed pressure, which is usually not useful.
	//
	// Added in version 261.
	MemoryPressureAbove systemdconf.Value

	// Sets the system-wide swap usage threshold above which the rule's action will be triggered. Takes a value specified in percent
	// (when suffixed with "%"), permille ("‰") or permyriad ("‱"), between 0% and 100%, inclusive. If unset, this condition
	// is not evaluated. A value of "100%" can never be exceeded and is therefore rejected with a warning; a value of "0%" fires as
	// soon as any swap is in use, which is usually not useful.
	//
	// Added in version 261.
	SwapUsageMax systemdconf.Value

	// Specifies the action to take when the rule's conditions are met. Takes one of "kill-all", "kill-by-pgscan", or "kill-by-swap".
	// This setting is mandatory; rulesets without Action= are ignored.
	//
	// "kill-all" sends SIGKILL to every process in the unit's cgroup hierarchy, including any descendant cgroups.
	//
	// "kill-by-pgscan" selects and kills the descendant cgroup with the highest recent page scan (reclaim) rate.
	//
	// "kill-by-swap" selects and kills the descendant cgroup with the highest swap usage.
	//
	// Added in version 261.
	Action systemdconf.Value

	// Sets the duration the conditions must be continuously met before the action is taken. Takes a time span value, see systemd.time
	// for details on the permitted syntax. Defaults to 0, i.e. the action is taken immediately when the conditions are met.
	//
	// Added in version 261.
	LastingSec systemdconf.Value
}
