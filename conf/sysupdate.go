// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// SysupdateFile represents sysupdate.transfer, sysupdate.d — Transfer Definition Files for Automatic Updates
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.transfer.html for details).
type SysupdateFile struct {
	systemdconf.File

	Transfer SysupdateTransferSection // general properties of this transfer
	Source   SysupdateSourceSection   // properties of the transfer source
	Target   SysupdateTargetSection   // properties of the transfer target
}

// SysupdateTransferSection represents general properties of this transfer
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.transfer.html#%5BTransfer%5D%20Section%20Options for details).
type SysupdateTransferSection struct {
	systemdconf.Section

	// Specifies the minimum version to require for this transfer to take place. If the source or target patterns in this transfer
	// definition match files older than this version they will be considered obsolete, and never be considered for the update
	// operation.
	//
	// Added in version 251.
	MinVersion systemdconf.Value

	// Specifies the maximum version to permit for this transfer. If the source or target patterns in this transfer definition
	// match files newer than this version they will be considered too new, and never be selected as candidate for the update operation,
	// nor may they be selected explicitly. They are otherwise treated like any other version, i.e. remain subject to vacuuming
	// and cleanup. This is useful to pin an installation to a specific version series. Note that instances newer than this version
	// that are already installed are not removed.
	//
	// Added in version 263.
	MaxVersion systemdconf.Value

	// Takes one or more version strings to mark as "protected". Protected versions are never removed while making room for new,
	// updated versions. This is useful to ensure that the currently booted OS version (or auxiliary resources associated with
	// it) is not replaced/overwritten during updates, in order to avoid runtime file system corruptions.
	//
	// Like many of the settings in these configuration files this setting supports specifier expansion. It's particularly
	// useful to set this setting to one of the "%A", "%B" or "%w" specifiers to automatically refer to the current OS version of
	// the running system. See below for details on supported specifiers.
	//
	// Added in version 251.
	ProtectVersion systemdconf.Value

	// Takes a boolean, defaults to yes. Controls whether to cryptographically verify downloaded resources (specifically:
	// validate the GPG signatures for downloaded SHA256SUMS manifest files, via their detached signature files SHA256SUMS.gpg
	// in combination with the system keyring consisting of /usr/lib/systemd/import-pubring.pgp and the local keyring in
	// /etc/systemd/import-pubring.pgp (or, if that does not exist, /etc/systemd/import-pubring.gpg).
	//
	// For UAPI.16 manifests (see ManifestFormat=) the signature is embedded in the manifest itself, as a signature object.
	// Only PKCS#7 signatures are supported, which must have been made with the private key of one of the X.509 certificates found
	// in the File Hierarchy for the Verification of OS Artifacts (VOA), i.e. in OS/manifest/sysupdate/x509/NAME-certificate.pem
	// below the VOA load paths /etc/voa/, /run/voa/, /usr/local/share/voa/ and /usr/share/voa/, where OS is derived from
	// os-release of the system (or of the root directory or image specified with --root= or --image=). Only artifact verifiers
	// are supported, i.e. certificates are not checked against trust anchors, they are trusted as they are. If no certificates
	// are found the transfer fails. Such signatures may be generated with systemd-manifest make --private-key=, and checked
	// against the same certificates with systemd-manifest verify --voa-context=sysupdate, see systemd-manifest.
	//
	// This option is essential to provide integrity guarantees for downloaded resources and thus should be left enabled, outside
	// of test environments.
	//
	// Note that the downloaded payload files are unconditionally checked against the SHA256 hashes listed in the manifest.
	// This option only controls whether the signatures of these manifests are verified.
	//
	// This option only has an effect if the source resource type is selected as url-file or url-tar, as integrity and authentication
	// checking is only available for transfers from remote sources.
	//
	// Added in version 251.
	Verify systemdconf.Value

	// Optionally takes a human-presentable URL to a website containing a change-log of the resource being updated.
	//
	// This may be set multiple times in a single transfer definition. If set multiple times, the values are gathered into a list
	// of URLs. Adding a value of the empty string will clear the existing list of all values.
	//
	// This setting supports specifier expansion. See below for details on supported specifiers. This setting will also expand
	// the "@v" wildcard pattern. See above for details.
	//
	// Added in version 257.
	ChangeLog systemdconf.Value

	// Optionally takes a URL to an AppStream catalog XML file. This may be used by software centers (such as GNOME Software or KDE
	// Discover) to present rich metadata about the resources being updated. This includes display names, changelogs, icons,
	// and more. The specified catalog must include special metadata to be correctly associated with systemd-sysupdate by the
	// software centers.
	//
	// This setting supports specifier expansion. See below for details on supported specifiers.
	//
	// Added in version 257.
	AppStream systemdconf.Value

	// A space-separated list of sysupdate.feature that this transfer belongs to, by name. This option may be specified more
	// than once, in which case the specified list of features is merged. If the empty string is assigned to this option, the list
	// is reset and all prior assignments will have no effect. For example: "Features=foo bar" specifies that the transfer belongs
	// to "foo.feature" and "bar.feature".
	//
	// If the list of features is empty, then this transfer is always used. If this transfer belongs to more than one feature, then
	// it will be used if any one of the listed features is enabled. A name that does not correspond to a defined feature will resolve
	// to an implicit feature that is always disabled.
	//
	// Added in version 257.
	Features systemdconf.Value

	// This is like Features=, except that all features listed here must be enabled for this transfer to be enabled. If both options
	// are specified, then they both apply: the transfer will be enabled only if all features specified here are enabled, and at
	// least one feature listed in Features= is enabled.
	//
	// Added in version 257.
	RequisiteFeatures systemdconf.Value
}

// SysupdateSourceSection represents properties of the transfer source
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.transfer.html#%5BSource%5D%20Section%20Options for details).
type SysupdateSourceSection struct {
	systemdconf.Section

	// Specifies the resource type of the source for the transfer. Takes one of url-file, url-tar, tar, regular-file, directory
	// or subvolume. For details about the resource types, see above. This option is mandatory.
	//
	// Note that only certain combinations of source and target resource types are supported, see above.
	//
	// Added in version 251.
	Type systemdconf.Value

	// Specifies where to find source versions of this resource.
	//
	// If the source type is selected as url-file or url-tar this must be a HTTP/HTTPS URL. Unless ManifestPath= is specified,
	// the URL is suffixed with /SHA256SUMS (and /SHA256SUMS.gpg for the detached signature file) or with /Uapi16Manifest (which
	// carries its signature inline), depending on ManifestFormat=, to acquire the manifest file. It is suffixed with the file
	// names listed in the manifest file in case an update is executed and a resource shall be downloaded.
	//
	// Alternatively, for these two source types a URL of the form "provider:[socket]/resource" may be specified, which refers
	// to a resource offered by a local service implementing the io.systemd.ResourceProvider Varlink interface on the AF_UNIX
	// socket socket (an absolute path). The resource part is an opaque name the service understands, which may contain slashes,
	// but no "." or ".." components. Such URLs are suffixed and otherwise treated exactly like HTTP/HTTPS URLs: /SHA256SUMS,
	// /SHA256SUMS.gpg and the file names from the manifest are appended to the resource part and requested from the service via
	// that interface. Verification hence works the same way as for HTTP/HTTPS sources; in particular Verify=yes requires the
	// service to offer the signature file too. This is primarily useful in combination with component providers, see sysupdate.component.
	//
	// For all other source resource types this must be a local path in the file system, referring to a local directory to find the
	// versions of this resource in.
	//
	// Added in version 251.
	Path systemdconf.Value

	// Specifies one or more file name match patterns that select the subset of files that are update candidates as source for this
	// transfer. See above for details on match patterns.
	//
	// This option is mandatory. Any pattern listed must contain at least the "@v" wildcard, so that a version identifier may be
	// extracted from the filename. All other wildcards are optional.
	//
	// The pattern may contain slash characters. In this case, it will match the file or directory in the corresponding subdirectory.
	// For example "MatchPattern=foo_@v/bar.efi" will match "bar.efi" in directory "foo_1". For url-file and url-tar sources,
	// the corresponding SHA256SUMS manifest may then list entries as subpaths such as "foo_1/bar.efi"; such entries are fetched
	// from the matching subpath of the source URL. Manifest entries that are absolute, non-normalized (containing "./", "../",
	// or "//" components), or that contain a "%" character are rejected.
	//
	// A "**/" prefix on a source MatchPattern= matches any number of subdirectories and will as a result only match the basename
	// against the rest of the pattern. For url-file and url-tar sources, SHA256SUMS entries may then list the file under any subpath
	// and the subpath is still used to construct the actual download URL. The pattern after "**/" must not contain further slashes.
	// The prefix is not accepted on target patterns or for the source Type=directory and Type=subvolume.
	//
	// Added in version 251.
	MatchPattern systemdconf.Value

	// Selects the format of the manifest file that lists the available versions of a url-file or url-tar source. Takes sha256sums,
	// which selects a SHA256SUMS file as generated by sha256sum, accompanied by a detached SHA256SUMS.gpg signature, see above.
	// Or uapi16, which selects a Uapi16Manifest file following the UAPI.16 File Manifest specification, i.e. a JSON-SEQ stream
	// with one object per file, carrying the file name, size and SHA256 digest of each file, as generated by systemd-manifest
	// or systemd-dissect --uapi16. Only regular files listed in the manifest are considered, and entries whose GPT partition
	// type does not match the target's MatchPartitionType= are ignored. The signatures embedded in UAPI.16 manifests are verified
	// against the certificates found in the VOA hierarchy, see Verify= above. Defaults to sha256sums. This option has no effect
	// for other source resource types.
	//
	// If a file object of a UAPI.16 manifest carries a "contents" array, the file is acquired from the sources listed there, instead
	// of by its name relative to Path=. Each entry is an alternative location of the same data, tried in the listed order until one
	// works: entries with a "file" field are downloaded from that (relative) file name resolved against Path=, entries with
	// a "url" field from that URL, and entries with a "literal" field carry the data inline. Entries with none of these three fields
	// refer to a file of the object's name, resolved against Path=. Relative file names are resolved against Path= even if ManifestPath=
	// is set, as the latter only redirects the acquisition of the manifest itself. The "encoding" field may be one of "gzip", "xz",
	// "zstd", "bzip2" or "lz4", in which case the data is decompressed on acquisition. The declared encoding is binding: the
	// data is strictly decoded with that algorithm (or taken as is, if none is declared), no detection of the compression format
	// from the data takes place. A source may carry more than the file, in which case the range of the decoded data starting at "offset"
	// and extending over the file's "size" is used. Downloaded sources are verified against their "encodedSha256" digest if
	// they carry one, except for sources that are not encoded but carry more than the file: of those only the range that makes up
	// the file is downloaded (via an HTTP range request), and their "encodedSha256" digest is not checked. If the source is encoded,
	// carries more than the file, or has no digest of its own, the decoded file is checked against the file's "sha256" digest. Downloaded
	// sources of "url-tar" resources, as well as inline data that is encoded, must consist of the file and nothing else, other
	// such sources are ignored.
	//
	// Entries with a "url" field may carry an "httpHeaders" object, listing additional HTTP header fields (e.g. "Authorization")
	// to send when downloading the URL. These fields are only sent to the origin (i.e. the combination of scheme, host and port)
	// of the URL: if the server redirects to a different origin, the fields are left out of the request to the new location. Entries
	// that list header fields relating to connection management, transfer and content encoding, ranges or caching (such as
	// "Host", "Range" or "Accept-Encoding"), which are managed by the download logic itself, are ignored. Note that the header
	// fields are part of the manifest, and hence protected by its signature, but not kept confidential: credentials should only
	// be placed in manifests that are not publicly accessible.
	//
	// The extended attributes in the "user" namespace listed in the "extendedAttributes" field of a file object of a UAPI.16
	// manifest are applied to the file or directory created when installing it. This is done on a best-effort basis: if the file
	// system does not support extended attributes, or they cannot be set for other reasons, the instance is installed without
	// them.
	//
	// Added in version 263.
	ManifestFormat systemdconf.Value

	// Specifies the URL of the manifest file for url-file and url-tar sources explicitly. If not specified, the manifest is acquired
	// from the URL specified in Path= suffixed with the manifest file name, see above. If specified, the manifest is acquired
	// from this URL instead. The manifest file may have any name, its detached signature file (if signature verification is enabled,
	// see Verify=) is acquired from the same URL suffixed with .gpg, or if that does not exist, suffixed with .asc. For example,
	// if "ManifestPath=https://example.com/foobar/manifests/foobar.sha256sums" is set, the signature is acquired from
	// "https://example.com/foobar/manifests/foobar.sha256sums.gpg". This is useful if the manifest is not served from
	// the same directory as the payload files, which are still acquired relative to Path=, following the file names listed in
	// the manifest. Must be a HTTP, HTTPS or "file://" URL. Specifiers are expanded, see below. This option is only supported
	// for url-file and url-tar sources.
	//
	// Added in version 263.
	ManifestPath systemdconf.Value

	// Takes a boolean argument, defaults to on. If enabled, source instances may be restricted to specific systems via extended
	// attributes in the "user" namespace. Each of the following extended attributes is checked against a property of the system
	// that is being updated (i.e. the system specified with --root=/--image=, if used):
	//
	// 	+---------------------------------+----------------------------------------------------------------------------------+
	// 	|       EXTENDED ATTRIBUTE        |                                 MATCHED AGAINST                                  |
	// 	+---------------------------------+----------------------------------------------------------------------------------+
	// 	| "user.uapi.match_hostname"      | The hostname, as configured in /etc/hostname if operating on a root directory or |
	// 	|                                 | image, the current hostname otherwise.                                           |
	// 	| "user.uapi.match_machine_id"    | The machine ID, see machine-id, formatted as 32 lowercase hexadecimal            |
	// 	|                                 | characters.                                                                      |
	// 	| "user.uapi.match_machine_tags"  | The machine tags, see TAGS= in machine-info.                                     |
	// 	| "user.uapi.match_image_id"      | IMAGE_ID= from os-release.                                                       |
	// 	| "user.uapi.match_image_version" | IMAGE_VERSION= from os-release.                                                  |
	// 	| "user.uapi.match_os_id"         | ID= from os-release.                                                             |
	// 	| "user.uapi.match_os_version"    | VERSION_ID= from os-release.                                                     |
	// 	+---------------------------------+----------------------------------------------------------------------------------+
	//
	// Each extended attribute contains a list of entries, separated by NUL bytes. A value without any NUL byte is a list with a single
	// entry. For all extended attributes but the two version ones, each entry is a shell-style glob pattern (see fnmatch), and
	// the instance matches if any of the entries matches the system property. For "user.uapi.match_machine_tags" the instance
	// matches if any entry matches any of the machine's tags. For "user.uapi.match_image_version" and "user.uapi.match_os_version"
	// each entry is a version comparison expression, i.e. a version prefixed with one of "<", "<=", "=", "!=", ">=", ">" (or a glob
	// pattern, optionally prefixed with "$=" or "!$="), the same syntax ConditionVersion= in systemd.unit accepts, and the
	// instance matches if all of the expressions hold.
	//
	// An instance that does not carry the extended attribute is not restricted by it. If the system property is not set (for example,
	// if /etc/os-release carries no IMAGE_ID=), an instance that carries the extended attribute does not match. An instance
	// whose extended attribute cannot be parsed does not match either. If multiple of these extended attributes are set, instances
	// must match all of them. Instances that do not match are ignored, as if they did not exist. The system properties are only read
	// once an instance actually carries one of these extended attributes.
	//
	// The extended attributes are taken from the "extendedAttributes" field of the file objects in UAPI.16 manifests (see ManifestFormat=),
	// as well as from the files and directories in the file system, for local sources. Note that systemd-manifest and systemd-dissect
	// --uapi16 do not include extended attributes in generated manifests by default, hence use systemd-manifest make --field=+user-xattr
	// to generate manifests that carry them. The partition table manifest generated with systemd-repart --manifest-gpt=
	// (which is the one suitable for consumption by systemd-sysupdate) always carries the extended attributes set with --match-xattr-image-id=
	// and related options of systemd-repart, regardless of --manifest-fields=. When an instance is installed from a source
	// with a UAPI.16 manifest, the "user" extended attributes listed in the manifest are applied to the file or directory created
	// (see ManifestFormat= above), hence the restrictions are retained. Installed instances are checked only if MatchXAttr=
	// is enabled in the [Target] section too, see below.
	//
	// This setting is intended to make specific versions unavailable to certain systems altogether, for example to offer a build
	// only to certain machines, or only to systems of a certain image type. Instances that do not match are simply not candidates
	// for the system: the newest version with matching instances is picked instead. It is not intended as a mechanism to make systems
	// pass through specific intermediary versions while updating, nor to offer different builds of the same version to different
	// systems.
	//
	// Note that a version is only offered as update if all transfers have a matching instance of it. If no instance of a version matches
	// for one transfer, the whole version is considered incomplete and is not offered at all. Hence, the extended attributes
	// should typically be applied to the instances of all transfers of a version alike. This also means that this setting cannot
	// be used to make a transfer optional. To make parts of an update optional, use Features= instead, see above.
	//
	// Example: the extended attribute of an instance suitable for any system running Fedora 41 or newer (but older than 50) may
	// be set with:
	//
	// 	# setfattr -n user.uapi.match_os_version -v '0x3e3d3431003c353000' foo_7.raw
	//
	// (This sets the NUL separated list ">=41", "<50".) Combined with "user.uapi.match_os_id" set to "fedora", only Fedora
	// systems of a suitable version will consider the instance (as long as MatchXAttr= is not turned off in the [Source] section
	// of the transfer file).
	//
	// Example: in order to offer version 8 to machines tagged "canary" before everybody else, set the extended attribute on its
	// instance with:
	//
	// 	# setfattr -n user.uapi.match_machine_tags -v canary foo_8.raw
	//
	// Machines that carry the "canary" tag (see TAGS= in machine-info) will update to version 8, while all others will skip it
	// and stay at (or update to) version 7. Once version 8 shall be offered to everybody, the extended attribute is simply removed
	// again.
	//
	// Added in version 263.
	MatchXAttr systemdconf.Value
}

// SysupdateTargetSection represents properties of the transfer target
// (see https://www.freedesktop.org/software/systemd/man/sysupdate.transfer.html#%5BTarget%5D%20Section%20Options for details).
type SysupdateTargetSection struct {
	systemdconf.Section

	// Specifies the resource type of the target for the transfer. Takes one of partition, regular-file, directory or subvolume.
	// For details about the resource types, see above. This option is mandatory.
	//
	// Note that only certain combinations of source and target resource types are supported, see above.
	//
	// Added in version 251.
	Type systemdconf.Value

	// Specifies a file system path where to look for already installed versions or place newly downloaded versions of this configured
	// resource. If Type= is set to partition, expects a path to a (whole) block device node, or the special string "auto" in which
	// case the block device which contains the root file system of the currently booted system is automatically determined and
	// used. If Type= is set to regular-file, directory or subvolume, must refer to a path in the local file system referencing
	// the directory to find or place the version files or directories under.
	//
	// With --root=, a partition target may refer to a regular disk image file inside the root, but not to a block device or the disk
	// backing a directory. With --image=, "auto" refers to the specified disk image.
	//
	// Note that this mechanism cannot be used to create or remove partitions, in case Type= is set to partition. Partitions must
	// exist already, and a special partition label "_empty" is used to indicate empty partitions. To automatically generate
	// suitable partitions on first boot, use a tool such as systemd-repart.
	//
	// Added in version 251.
	Path systemdconf.Value

	// Specifies what anchor point Path= should be relative to. Takes one of root, esp, xbootldr, boot or explicit. If unspecified,
	// defaults to root.
	//
	// If set to root, esp, xbootldr, the specified Path= will be resolved relative to the mount point of the corresponding partition,
	// as defined by the UAPI.1 Boot Loader Specification.
	//
	// If set to boot, the specified Path= will be resolved relative to the mount point of the $BOOT partition (i.e. the ESP or XBOOTLDR),
	// as defined by the UAPI.1 Boot Loader Specification.
	//
	// If set to explicit, the specified Path= will be resolved relative to the directory specified with --transfer-source=
	// when invoking systemd-sysupdate.
	//
	// The values esp, xbootldr, and boot are only supported when Type= is set to regular-file or directory.
	//
	// Added in version 254.
	PathRelativeTo systemdconf.Value

	// Specifies one or more file name or partition label match patterns that select the subset of files or partitions that are
	// update candidates as targets for this transfer. See above for details on match patterns.
	//
	// This option is mandatory. Any pattern listed must contain at least the "@v" wildcard, so that a version identifier may be
	// extracted from the filename. All other wildcards are optional.
	//
	// This pattern is both used for matching existing installed versions and for determining the name of new versions to install.
	// If multiple patterns are specified, the first specified is used for naming newly installed versions.
	//
	// If the target type is regular-file or directory, the pattern may contain slash characters. In this case, it will match the
	// file or directory in corresponding subdirectory. For example "MatchPattern=foo_@v/bar.efi" will match "bar.efi"
	// in directory "foo_1". Directories in the path will be created when file is installed. Empty directories will be removed
	// when file is removed.
	//
	// File and directory targets are a good fit for ".v/" directories, which allow consumers to automatically pick the newest
	// installed version, see systemd.v. These expect a much stricter naming scheme than what MatchPattern= permits: the entries
	// of a directory NAME.SUFFIX.v/ should be named NAME_VERSION.SUFFIX, optionally with the boot assessment counters appended
	// to the version. Hence, the recommended pattern for such a target is "NAME_@v.SUFFIX" (or "NAME_@v+@l-@d.SUFFIX" if boot
	// assessment counters shall be used). For example, for "Path=/var/lib/machines/foobar.raw.v", use "MatchPattern=foobar_@v.raw",
	// and for a directory target with "Path=/var/lib/machines/foobar.v", use "MatchPattern=foobar_@v".
	//
	// Added in version 251.
	MatchPattern systemdconf.Value

	// When the target Type= is chosen as partition, specifies the GPT partition type to look for. Only partitions of this type
	// are considered, all other partitions are ignored. If not specified, the GPT partition type linux-generic is used. Accepts
	// either a literal type UUID or a symbolic type identifier. For a list of supported type identifiers, see the Type= setting
	// in repart.d.
	//
	// Added in version 251.
	MatchPartitionType systemdconf.Value

	// Takes a boolean argument, defaults to off (unlike the setting of the same name in the [Source] section, which defaults to
	// on). Works like that (see above), but applies to installed instances, whose extended attributes are read from the installed
	// files and directories. Installed instances that do not match are ignored, as if they did not exist: they are neither considered
	// when determining the currently installed version, nor removed to make room for new instances (see InstancesMax=). Not
	// supported for partition targets, as partitions do not carry extended attributes.
	//
	// Added in version 263.
	MatchXAttr systemdconf.Value

	// When the target Type= is picked as partition, selects the GPT partition UUID and partition flags to use for the updated partition.
	// Expects a valid UUID string, a hexadecimal integer, or booleans, respectively. If not set, but the source match pattern
	// includes wildcards for these fields (i.e. "@u", "@f", "@a", or "@g"), the values from the patterns are used. If neither
	// configured with wildcards or these explicit settings, the values are left untouched. If both the overall PartitionFlags=
	// flags setting and the individual flag settings PartitionNoAuto= and PartitionGrowFileSystem= are used (or the wildcards
	// for them), then the latter override the former, i.e. the individual flag bit overrides the overall flags value. See UAPI.2
	// Discoverable Partitions Specification for details about these flags.
	//
	// Note that these settings are not used for matching, they only have effect on newly written partitions in case a transfer
	// takes place.
	//
	// Added in version 251.
	PartitionUUID systemdconf.Value

	// When the target Type= is picked as partition, selects the GPT partition UUID and partition flags to use for the updated partition.
	// Expects a valid UUID string, a hexadecimal integer, or booleans, respectively. If not set, but the source match pattern
	// includes wildcards for these fields (i.e. "@u", "@f", "@a", or "@g"), the values from the patterns are used. If neither
	// configured with wildcards or these explicit settings, the values are left untouched. If both the overall PartitionFlags=
	// flags setting and the individual flag settings PartitionNoAuto= and PartitionGrowFileSystem= are used (or the wildcards
	// for them), then the latter override the former, i.e. the individual flag bit overrides the overall flags value. See UAPI.2
	// Discoverable Partitions Specification for details about these flags.
	//
	// Note that these settings are not used for matching, they only have effect on newly written partitions in case a transfer
	// takes place.
	//
	// Added in version 251.
	PartitionFlags systemdconf.Value

	// When the target Type= is picked as partition, selects the GPT partition UUID and partition flags to use for the updated partition.
	// Expects a valid UUID string, a hexadecimal integer, or booleans, respectively. If not set, but the source match pattern
	// includes wildcards for these fields (i.e. "@u", "@f", "@a", or "@g"), the values from the patterns are used. If neither
	// configured with wildcards or these explicit settings, the values are left untouched. If both the overall PartitionFlags=
	// flags setting and the individual flag settings PartitionNoAuto= and PartitionGrowFileSystem= are used (or the wildcards
	// for them), then the latter override the former, i.e. the individual flag bit overrides the overall flags value. See UAPI.2
	// Discoverable Partitions Specification for details about these flags.
	//
	// Note that these settings are not used for matching, they only have effect on newly written partitions in case a transfer
	// takes place.
	//
	// Added in version 251.
	PartitionNoAuto systemdconf.Value

	// When the target Type= is picked as partition, selects the GPT partition UUID and partition flags to use for the updated partition.
	// Expects a valid UUID string, a hexadecimal integer, or booleans, respectively. If not set, but the source match pattern
	// includes wildcards for these fields (i.e. "@u", "@f", "@a", or "@g"), the values from the patterns are used. If neither
	// configured with wildcards or these explicit settings, the values are left untouched. If both the overall PartitionFlags=
	// flags setting and the individual flag settings PartitionNoAuto= and PartitionGrowFileSystem= are used (or the wildcards
	// for them), then the latter override the former, i.e. the individual flag bit overrides the overall flags value. See UAPI.2
	// Discoverable Partitions Specification for details about these flags.
	//
	// Note that these settings are not used for matching, they only have effect on newly written partitions in case a transfer
	// takes place.
	//
	// Added in version 251.
	PartitionGrowFileSystem systemdconf.Value

	// Takes a boolean. When the target Type= is picked as partition, controls whether the remainder of the partition is overwritten
	// with zeroes after the payload has been written into it. If disabled, only as much of the partition is written as the payload
	// is large, and whatever data was previously stored in the rest of the partition remains in place. If enabled, everything
	// from the end of the payload up to the end of the partition is zeroed out, so that no remnants of an earlier, larger payload survive.
	// On block devices this is offloaded to the kernel and hence the storage device where possible.
	//
	// If not specified, defaults to on for Verity signature partitions (i.e. if MatchPartitionType= selects one of the "*-verity-sig"
	// types) and off for all other partition types. Verity signature partitions carry a JSON object that must be followed by zero
	// bytes only, up to the end of the partition, while the artifacts installed into them (for example as generated via the --split=
	// mode of systemd-repart) generally do not carry this padding.
	//
	// Added in version 263.
	PartitionZeroFill systemdconf.Value

	// Controls whether to mark the resulting file, subvolume or partition read-only. If the target type is partition this controls
	// the ReadOnly partition flag, as per UAPI.2 Discoverable Partitions Specification, similar to the PartitionNoAuto=
	// and PartitionGrowFileSystem= flags described above. If the target type is regular-file, the writable bit is removed
	// from the access mode. If the target type is subvolume, the subvolume will be marked read-only as a whole. Finally, if the
	// target Type= is selected as directory, the "immutable" file attribute is set, see chattr for details.
	//
	// Added in version 251.
	ReadOnly systemdconf.Value

	// The UNIX file access mode to use for newly created files in case the target resource type is picked as regular-file. Expects
	// an octal integer, in typical UNIX fashion. If not set, but the source match pattern includes a wildcard for this field (i.e.
	// "@t"), the value from the pattern is used.
	//
	// Note that this setting is not used for matching, it only has an effect on newly written files when a transfer takes place.
	//
	// Added in version 251.
	Mode systemdconf.Value

	// These options take positive, decimal integers, and control the number of attempts done and left for this file. These settings
	// are useful for managing kernel images, following the scheme defined in Automatic Boot Assessment, and only have an effect
	// if the target pattern includes the "@d" or "@l" wildcards.
	//
	// Added in version 251.
	TriesDone systemdconf.Value

	// These options take positive, decimal integers, and control the number of attempts done and left for this file. These settings
	// are useful for managing kernel images, following the scheme defined in Automatic Boot Assessment, and only have an effect
	// if the target pattern includes the "@d" or "@l" wildcards.
	//
	// Added in version 251.
	TriesLeft systemdconf.Value

	// Takes a decimal integer equal to or greater than 2. This configures how many concurrent versions of the resource to keep.
	// Whenever a new update is initiated it is made sure that no more than the number of versions specified here minus one exist
	// in the target. Any excess versions are deleted (in case the target Type= of regular-file, directory, subvolume is used)
	// or emptied (in case the target Type= of partition is used; emptying in this case simply means to set the partition label to
	// the special string "_empty"; note that no partitions are actually removed). After an update is completed the number of
	// concurrent versions of the target resources is equal to or below the number specified here.
	//
	// Note that this setting may be set differently for each transfer. However, it generally is advisable to keep this setting
	// the same for all transfers, since otherwise incomplete combinations of files or partitions will be left installed.
	//
	// If the target Type= is selected as partition, the number of concurrent versions to keep is additionally restricted by the
	// number of partition slots of the right type in the partition table. I.e. if there are only 2 partition slots for the selected
	// partition type, setting this value larger than 2 is without effect, since no more than 2 concurrent versions could be stored
	// in the image anyway.
	//
	// Added in version 251.
	InstancesMax systemdconf.Value

	// Takes a boolean argument. If this option is enabled (which is the default) before initiating an update, all left-over,
	// incomplete updates from a previous attempt are removed from the target directory. This only has an effect if the target
	// resource Type= is selected as regular-file, directory or subvolume.
	//
	// Added in version 251.
	RemoveTemporary systemdconf.Value

	// Takes a symlink name as argument. If this option is used, as the last step of the update a symlink under the specified name
	// is created/updated pointing to the completed update. This is useful in to provide a stable name always pointing to the newest
	// version of the resource. This is only supported if the target resource Type= is selected as regular-file, directory or
	// subvolume.
	//
	// Added in version 251.
	CurrentSymlink systemdconf.Value
}
