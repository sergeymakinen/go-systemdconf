// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package network

import "github.com/sergeymakinen/go-systemdconf/v4"

// DNSSDFile represents systemd.dnssd — DNS-SD configuration
// (see https://www.freedesktop.org/software/systemd/man/systemd.dnssd.html for details).
type DNSSDFile struct {
	systemdconf.File

	Service DNSSDServiceSection // discoverable network service announced in a local network with Multicast DNS broadcasts
}

// DNSSDServiceSection represents discoverable network service announced in a local network with Multicast DNS broadcasts
// (see https://www.freedesktop.org/software/systemd/man/systemd.dnssd.html#%5BService%5D%20Section%20Options for details).
type DNSSDServiceSection struct {
	systemdconf.Section

	// An instance name of the network service as defined in the section 4.1.1 of RFC 6763, e.g. "webserver".
	//
	// The option supports simple specifier expansion. The following expansions are understood:
	//
	// 	+-----------+--------------------------------+--------------------------------+
	// 	| SPECIFIER |            MEANING             |            DETAILS             |
	// 	+-----------+--------------------------------+--------------------------------+
	// 	| "%a"      | Architecture                   | A short string identifying     |
	// 	|           |                                | the architecture of the        |
	// 	|           |                                | local system. A string such    |
	// 	|           |                                | as x86, x86-64 or arm64. See   |
	// 	|           |                                | the architectures defined      |
	// 	|           |                                | for ConditionArchitecture= in  |
	// 	|           |                                | systemd.unit for a full list.  |
	// 	| "%A"      | Operating system image version | The operating system image     |
	// 	|           |                                | version identifier of the      |
	// 	|           |                                | running system, as read from   |
	// 	|           |                                | the IMAGE_VERSION= field of    |
	// 	|           |                                | /etc/os-release. If not set,   |
	// 	|           |                                | resolves to an empty string.   |
	// 	|           |                                | See os-release for more        |
	// 	|           |                                | information.                   |
	// 	| "%b"      | Boot ID                        | The boot ID of the running     |
	// 	|           |                                | system, formatted as           |
	// 	|           |                                | string. See random for more    |
	// 	|           |                                | information.                   |
	// 	| "%B"      | Operating system build ID      | The operating system build     |
	// 	|           |                                | identifier of the running      |
	// 	|           |                                | system, as read from           |
	// 	|           |                                | the BUILD_ID= field of         |
	// 	|           |                                | /etc/os-release. If not set,   |
	// 	|           |                                | resolves to an empty string.   |
	// 	|           |                                | See os-release for more        |
	// 	|           |                                | information.                   |
	// 	| "%H"      | Host name                      | The hostname of the running    |
	// 	|           |                                | system.                        |
	// 	| "%m"      | Machine ID                     | The machine ID of the running  |
	// 	|           |                                | system, formatted as string.   |
	// 	|           |                                | See machine-id for more        |
	// 	|           |                                | information.                   |
	// 	| "%M"      | Operating system image         | The operating system image     |
	// 	|           | identifier                     | identifier of the running      |
	// 	|           |                                | system, as read from           |
	// 	|           |                                | the IMAGE_ID= field of         |
	// 	|           |                                | /etc/os-release. If not set,   |
	// 	|           |                                | resolves to an empty string.   |
	// 	|           |                                | See os-release for more        |
	// 	|           |                                | information.                   |
	// 	| "%o"      | Operating system ID            | The operating system           |
	// 	|           |                                | identifier of the running      |
	// 	|           |                                | system, as read from the ID=   |
	// 	|           |                                | field of /etc/os-release.      |
	// 	|           |                                | See os-release for more        |
	// 	|           |                                | information.                   |
	// 	| "%v"      | Kernel release                 | Identical to uname -r output.  |
	// 	| "%w"      | Operating system version ID    | The operating system           |
	// 	|           |                                | version identifier of the      |
	// 	|           |                                | running system, as read from   |
	// 	|           |                                | the VERSION_ID= field of       |
	// 	|           |                                | /etc/os-release. If not set,   |
	// 	|           |                                | resolves to an empty string.   |
	// 	|           |                                | See os-release for more        |
	// 	|           |                                | information.                   |
	// 	| "%W"      | Operating system variant ID    | The operating system           |
	// 	|           |                                | variant identifier of the      |
	// 	|           |                                | running system, as read from   |
	// 	|           |                                | the VARIANT_ID= field of       |
	// 	|           |                                | /etc/os-release. If not set,   |
	// 	|           |                                | resolves to an empty string.   |
	// 	|           |                                | See os-release for more        |
	// 	|           |                                | information.                   |
	// 	| "%%"      | Single percent sign            | Use "%%" in place of "%" to    |
	// 	|           |                                | specify a single percent sign. |
	// 	+-----------+--------------------------------+--------------------------------+
	//
	// Added in version 236.
	Name systemdconf.Value

	// A type of the network service as defined in the section 4.1.2 of RFC 6763, e.g. "_http._tcp". The service name, i.e. the first
	// label without the leading underscore, must be a valid service name as defined in the section 5.1 of RFC 6335: at most 15 characters
	// long, consisting of US-ASCII letters, digits, and hyphens, containing at least one letter, not beginning or ending with
	// a hyphen, and not containing consecutive hyphens. The second label must be either "_tcp" or "_udp".
	//
	// Added in version 236.
	Type systemdconf.Value

	// A subtype of the network service as defined in the section 7.1 of RFC 6763, e.g. "_printer".
	//
	// Added in version 256.
	SubType systemdconf.Value

	// An IP port number of the network service, in the range 1…65535. This setting is mandatory.
	//
	// Added in version 236.
	Port systemdconf.Value

	// A priority number set in SRV resource records corresponding to the network service.
	//
	// Added in version 236.
	Priority systemdconf.Value

	// A weight number set in SRV resource records corresponding to the network service.
	//
	// Added in version 236.
	Weight systemdconf.Value

	// A whitespace-separated list of arbitrary key/value pairs conveying additional information about the named service
	// in the corresponding TXT resource record, e.g. "path=/portal/index.html". Keys and values can contain C-style escape
	// sequences which get translated upon reading configuration files. Keys must be non-empty and consist of printable US-ASCII
	// characters, as defined in section 6.4 of RFC 6763, and are compared case-insensitively. If the same key is specified more
	// than once in an assignment, only the first one is used. Each pair, including the key, "=", and the value, must not be longer
	// than 255 bytes, and the TXT resource record created by an assignment must not be larger than 1300 bytes as recommended in
	// section 6.2 of RFC 6763, where each pair takes one more byte for its length. A key without "=" (e.g. "key") is announced as
	// a boolean attribute, while a key followed by "=" and an empty value (e.g. "key=") is announced as an attribute with an empty
	// value, as defined in section 6.4 of RFC 6763.
	//
	// This option together with TxtData= may be specified more than once, in which case multiple TXT resource records will be
	// created for the service, up to 16 by default. If the empty string is assigned to this option, the list is reset and all prior
	// assignments will have no effect.
	//
	// Added in version 236.
	TxtText systemdconf.Value

	// A whitespace-separated list of arbitrary key/value pairs conveying additional information about the named service
	// in the corresponding TXT resource record where values are base64-encoded string representing any binary data, e.g. "data=YW55IGJpbmFyeSBkYXRhCg==".
	// Keys can contain C-style escape sequences which get translated upon reading configuration files. As with TxtText=, "key"
	// and "key=" are announced as a boolean attribute and an attribute with an empty value, respectively.
	//
	// This option together with TxtText= may be specified more than once, in which case multiple TXT resource records will be
	// created for the service, up to 16 by default. If the empty string is assigned to this option, the list is reset and all prior
	// assignments will have no effect.
	//
	// Added in version 236.
	TxtData systemdconf.Value
}
