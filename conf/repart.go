// Code generated from systemd 263 by generatesdconf. DO NOT EDIT.

package conf

import "github.com/sergeymakinen/go-systemdconf/v4"

// RepartFile represents repart.d — Partition Definition Files for Automatic Boot-Time Repartitioning
// (see https://www.freedesktop.org/software/systemd/man/repart.d.html for details).
type RepartFile struct {
	systemdconf.File

	Partition RepartPartitionSection // basic properties of partitions of block devices of the local system
}

// RepartPartitionSection represents basic properties of partitions of block devices of the local system
// (see https://www.freedesktop.org/software/systemd/man/repart.d.html#%5BPartition%5D%20Section%20Options for details).
type RepartPartitionSection struct {
	systemdconf.Section

	// The GPT partition type UUID to match. This may be a GPT partition type UUID such as 4f68bce3-e8cd-4db1-96e7-fbcaf984b709,
	// or an identifier.
	//
	// The supported identifiers are:
	//
	// 	+------------------------------------------+-------------------------------------------------------------------------------+
	// 	|                IDENTIFIER                |                                  EXPLANATION                                  |
	// 	+------------------------------------------+-------------------------------------------------------------------------------+
	// 	| esp                                      | EFI System Partition                                                          |
	// 	| xbootldr                                 | Extended Boot Loader Partition                                                |
	// 	| swap                                     | Swap partition                                                                |
	// 	| home                                     | Home (/home/) partition                                                       |
	// 	| srv                                      | Server data (/srv/) partition                                                 |
	// 	| var                                      | Variable data (/var/) partition                                               |
	// 	| tmp                                      | Temporary data (/var/tmp/) partition                                          |
	// 	| linux-generic                            | Generic Linux file system partition                                           |
	// 	| root                                     | Root file system partition type appropriate for the local architecture (an    |
	// 	|                                          | alias for an architecture root file system partition type listed below, e.g.  |
	// 	|                                          | root-x86-64)                                                                  |
	// 	| root-verity, root-vty                    | Verity data for the root file system partition for the local architecture     |
	// 	| root-verity-sig, root-vsig               | Verity signature data for the root file system partition for the local        |
	// 	|                                          | architecture                                                                  |
	// 	| root-secondary, root2                    | Root file system partition of the secondary architecture of the local         |
	// 	|                                          | architecture (usually the matching 32-bit architecture for the local 64-bit   |
	// 	|                                          | architecture)                                                                 |
	// 	| root-secondary-verity, root-vty2         | Verity data for the root file system partition of the secondary architecture  |
	// 	| root-secondary-verity-sig, root-vsig2    | Verity signature data for the root file system partition of the secondary     |
	// 	|                                          | architecture                                                                  |
	// 	| root-{arch}                              | Root file system partition of the given architecture (such as root-x86-64 or  |
	// 	|                                          | root-riscv64)                                                                 |
	// 	| root-{arch}-verity, root-{arch}-vty      | Verity data for the root file system partition of the given architecture      |
	// 	| root-{arch}-verity-sig, root-{arch}-vsig | Verity signature data for the root file system partition of the given         |
	// 	|                                          | architecture                                                                  |
	// 	| usr                                      | /usr/ file system partition type appropriate for the local architecture (an   |
	// 	|                                          | alias for an architecture /usr/ file system partition type listed below, e.g. |
	// 	|                                          | usr-x86-64)                                                                   |
	// 	| usr-verity, usr-vty                      | Verity data for the /usr/ file system partition for the local architecture    |
	// 	| usr-verity-sig, usr-vsig                 | Verity signature data for the /usr/ file system partition for the local       |
	// 	|                                          | architecture                                                                  |
	// 	| usr-secondary, usr2                      | /usr/ file system partition of the secondary architecture of the local        |
	// 	|                                          | architecture (usually the matching 32-bit architecture for the local 64-bit   |
	// 	|                                          | architecture)                                                                 |
	// 	| usr-secondary-verity, usr-vty2           | Verity data for the /usr/ file system partition of the secondary architecture |
	// 	| usr-secondary-verity-sig, usr-vsig2      | Verity signature data for the /usr/ file system partition of the secondary    |
	// 	|                                          | architecture                                                                  |
	// 	| usr-{arch}                               | /usr/ file system partition of the given architecture                         |
	// 	| usr-{arch}-verity, usr-{arch}-vty        | Verity data for the /usr/ file system partition of the given architecture     |
	// 	| usr-{arch}-verity-sig, usr-{arch}-vsig   | Verity signature data for the /usr/ file system partition of the given        |
	// 	|                                          | architecture                                                                  |
	// 	+------------------------------------------+-------------------------------------------------------------------------------+
	//
	// Architecture specific partition types can use one of these architecture identifiers: alpha, arc, arm (32-bit), arm64
	// (64-bit, aka aarch64), ia64, loongarch64, mips-le, mips64-le, parisc, ppc, ppc64, ppc64-le, riscv32, riscv64, s390,
	// s390x, tilegx, x86 (32-bit, aka i386) and x86-64 (64-bit, aka amd64).
	//
	// In partition type identifiers, -vty stands for -verity, -vsig stands for -verity-sig, and a 2 suffix stands for -secondary.
	// For example, usr-vsig2 is the same partition type as usr-secondary-verity-sig. The partition identifiers in systemd.image-policy
	// and systemd.image-filter accept the same abbreviations.
	//
	// GPT limits partition labels to 36 characters. Use an abbreviated identifier in Label= to leave more room for a version string,
	// for example "usr-x86-64-vsig_1.2.3". The label that systemd-repart derives from the partition type when Label= is not
	// set uses the long spelling. systemd-repart always shows partition types with the long spelling.
	//
	// Most of the partition type UUIDs listed above are defined in the UAPI.2 Discoverable Partitions Specification.
	//
	// Added in version 245.
	Type systemdconf.Value

	// The textual label to assign to the partition if none is assigned yet. Note that this setting is not used for matching. It is
	// also not used when a label is already set for an existing partition. It is thus only used when a partition is newly created
	// or when an existing one had no label set (that is: an empty label). If not specified, a label derived from the partition type
	// is automatically used. Simple specifier expansion is supported, see below.
	//
	// Added in version 245.
	Label systemdconf.Value

	// The textual label to assign to the LUKS superblock if applicable. If not specified defaults to the same string as the partition
	// label (see Label= above), however prefixed with "luks-". This setting has no effect if encryption is not enabled for this
	// partition.
	//
	// Added in version 259.
	VolumeLabel systemdconf.Value

	// The UUID to assign to the partition if none is assigned yet. Note that this setting is not used for matching. It is also not
	// used when a UUID is already set for an existing partition. It is thus only used when a partition is newly created or when an
	// existing one had a all-zero UUID set. If set to "null", the UUID is set to all zeroes. If not specified a UUID derived from the
	// partition type is automatically used.
	//
	// Added in version 246.
	UUID systemdconf.Value

	// A numeric priority to assign to this partition, in the range -2147483648…2147483647, with smaller values indicating
	// higher priority, and higher values indicating smaller priority. This priority is used in case the configured size constraints
	// on the defined partitions do not permit fitting all partitions onto the available disk space. If the partitions do not fit,
	// the highest numeric partition priority of all defined partitions is determined, and all defined partitions with this
	// priority are removed from the list of new partitions to create (which may be multiple, if the same priority is used for multiple
	// partitions). The fitting algorithm is then tried again. If the partitions still do not fit, the now highest numeric partition
	// priority is determined, and the matching partitions removed too, and so on. Partitions of a priority of 0 or lower are never
	// removed. If all partitions with a priority above 0 are removed and the partitions still do not fit on the device the operation
	// fails. Note that this priority has no effect on ordering partitions, for that use the alphabetical order of the filenames
	// of the partition definition files. Defaults to 0.
	//
	// Added in version 245.
	Priority systemdconf.Value

	// A numeric weight to assign to this partition in the range 0…1000000. Available disk space is assigned the defined partitions
	// according to their relative weights (subject to the size constraints configured with SizeMinBytes=, SizeMaxBytes=),
	// so that a partition with weight 2000 gets double the space as one with weight 1000, and a partition with weight 333 a third
	// of that. Defaults to 1000.
	//
	// The Weight= setting is used to distribute available disk space in an "elastic" fashion, based on the disk size and existing
	// partitions. If a partition shall have a fixed size use both SizeMinBytes= and SizeMaxBytes= with the same value in order
	// to fixate the size to one value, in which case the weight has no effect.
	//
	// Added in version 245.
	Weight systemdconf.Value

	// Similar to Weight=, but sets a weight for the free space after the partition (the "padding"). When distributing available
	// space the weights of all partitions and all defined padding is summed, and then each partition and padding gets the fraction
	// defined by its weight. Defaults to 0, i.e. by default no padding is applied.
	//
	// Padding is useful if empty space shall be left for later additions or a safety margin at the end of the device or between partitions.
	//
	// Added in version 245.
	PaddingWeight systemdconf.Value

	// Specifies minimum and maximum size constraints in bytes. Takes the usual K, M, G, T, … suffixes (to the base of 1024). If SizeMinBytes=
	// is specified the partition is created at or grown to at least the specified size. If SizeMaxBytes= is specified the partition
	// is created at or grown to at most the specified size. The precise size is determined through the weight value configured
	// with Weight=, see above. When SizeMinBytes= is set equal to SizeMaxBytes= the configured weight has no effect as the partition
	// is explicitly sized to the specified fixed value. Note that partitions are never created smaller than 4096 bytes, and since
	// partitions are never shrunk the previous size of the partition (in case the partition already exists) is also enforced
	// as lower bound for the new size. The values should be specified as multiples of 4096 bytes, and are rounded upwards (in case
	// of SizeMinBytes=) or downwards (in case of SizeMaxBytes=) otherwise. If the backing device does not provide enough space
	// to fulfill the constraints placing the partition will fail. For partitions that shall be created, depending on the setting
	// of Priority= (see above) the partition might be dropped and the placing algorithm restarted. By default, a minimum size
	// constraint of 10M and no maximum size constraint is set.
	//
	// If Format= is set, the minimum size is automatically raised to the minimum file system size for the selected file system
	// type, if known. Moreover, for the ESP/XBOOTLDR partitions the minimum is raised to 100M (for 512b sector images) or 260M
	// (for 4K sector images) automatically, if specified smaller.
	//
	// Added in version 245.
	SizeMinBytes systemdconf.Value

	// Specifies minimum and maximum size constraints in bytes. Takes the usual K, M, G, T, … suffixes (to the base of 1024). If SizeMinBytes=
	// is specified the partition is created at or grown to at least the specified size. If SizeMaxBytes= is specified the partition
	// is created at or grown to at most the specified size. The precise size is determined through the weight value configured
	// with Weight=, see above. When SizeMinBytes= is set equal to SizeMaxBytes= the configured weight has no effect as the partition
	// is explicitly sized to the specified fixed value. Note that partitions are never created smaller than 4096 bytes, and since
	// partitions are never shrunk the previous size of the partition (in case the partition already exists) is also enforced
	// as lower bound for the new size. The values should be specified as multiples of 4096 bytes, and are rounded upwards (in case
	// of SizeMinBytes=) or downwards (in case of SizeMaxBytes=) otherwise. If the backing device does not provide enough space
	// to fulfill the constraints placing the partition will fail. For partitions that shall be created, depending on the setting
	// of Priority= (see above) the partition might be dropped and the placing algorithm restarted. By default, a minimum size
	// constraint of 10M and no maximum size constraint is set.
	//
	// If Format= is set, the minimum size is automatically raised to the minimum file system size for the selected file system
	// type, if known. Moreover, for the ESP/XBOOTLDR partitions the minimum is raised to 100M (for 512b sector images) or 260M
	// (for 4K sector images) automatically, if specified smaller.
	//
	// Added in version 245.
	SizeMaxBytes systemdconf.Value

	// Specifies minimum and maximum size constraints in bytes for the free space after the partition (the "padding"). Semantics
	// are similar to SizeMinBytes= and SizeMaxBytes=, except that unlike partition sizes free space can be shrunk and can be
	// as small as zero. By default, no size constraints on padding are set, so that only PaddingWeight= determines the size of
	// the padding applied.
	//
	// Added in version 245.
	PaddingMinBytes systemdconf.Value

	// Specifies minimum and maximum size constraints in bytes for the free space after the partition (the "padding"). Semantics
	// are similar to SizeMinBytes= and SizeMaxBytes=, except that unlike partition sizes free space can be shrunk and can be
	// as small as zero. By default, no size constraints on padding are set, so that only PaddingWeight= determines the size of
	// the padding applied.
	//
	// Added in version 245.
	PaddingMaxBytes systemdconf.Value

	// Pins this partition to an explicit byte offset from the beginning of the disk. Takes a size in bytes, with the usual K, M, G,
	// T, … suffixes (to the base of 1024). When set, newly created partitions are placed exactly at the specified offset rather
	// than being automatically positioned after previous partitions. The setting only governs the placement of newly created
	// partitions: if the partition already exists on disk at a different offset it is left untouched and a warning is emitted.
	// The offset must be non-zero and a multiple of the device sector size. Assigning an empty string resets the setting, so that
	// the partition is placed automatically again.
	//
	// This setting is primarily intended for embedded platforms where a bootloader image must reside at a specific sector offset
	// that precedes the normal first usable LBA of a GPT partition table. When creating a new partition table from scratch and
	// the configured offset is below the default first usable LBA, systemd-repart automatically lowers the GPT first LBA to
	// accommodate it. On existing partition tables the first usable LBA is not modified; an offset below the first usable LBA
	// of the existing partition table is refused, and so is replacing an existing partition table with --empty=force, as the
	// first usable LBA cannot be lowered in that case. Use a blank device or --empty=create instead. Offsets that fall into the
	// GPT header or the partition entry array at the beginning of the disk are refused as well.
	//
	// Partitions with a fixed offset are allocated before all other partitions, from the same free space as them. Only their position
	// is fixed: their size is determined like for any other partition, i.e. it is bounded by SizeMinBytes= and SizeMaxBytes=
	// and weighted by Weight=. Any space that remains between a fixed-offset partition and the next fixed-offset or existing
	// partition may hence be used for other partitions, or for growing the partition. To keep the size of the partition exact,
	// set SizeMinBytes= and SizeMaxBytes= to the same value. The offset of the partition is not rounded to the grain size, see
	// --grain-size= in systemd-repart, which continues to apply to all other partitions. New partitions with a fixed offset
	// must be placed in the free space in front of the first existing partition, or on an empty disk, and must not overlap with each
	// other. A partition with a fixed offset cannot be combined with Priority= or SupplementFor=, and cannot be the target of
	// SupplementFor= of another partition.
	//
	// Added in version 263.
	FixedOffsetBytes systemdconf.Value

	// Takes a path to a regular file, block device node, char device node or directory, or the special value "auto". If specified
	// and the partition is newly created, the data from the specified path is written to the newly created partition, on the block
	// level. If a directory is specified, the backing block device of the file system the directory is on is determined, and the
	// data read directly from that. This option is useful to efficiently replicate existing file systems onto new partitions
	// on the block level — for example to build a simple OS installer or an OS image builder. Specify /dev/urandom as value to initialize
	// a partition with random data.
	//
	// If the special value "auto" is specified, the source to copy from is automatically picked up from the running system (or
	// the image specified with --image= — if used). A partition that matches both the configured partition type (as declared
	// with Type= described above), and the currently mounted directory appropriate for that partition type is determined.
	// For example, if the partition type is set to "root" the partition backing the root directory (/) is used as source to copy
	// from — if its partition type is set to "root" as well. If the declared type is "usr" the partition backing /usr/ is used as source
	// to copy blocks from — if its partition type is set to "usr" too. The logic is capable of automatically tracking down the backing
	// partitions for encrypted and Verity-enabled volumes. "CopyBlocks=auto" is useful for implementing "self-replicating"
	// systems, i.e. systems that are their own installer.
	//
	// The file specified here must have a size that is a multiple of the basic block size 512 and not be empty. If this option is used,
	// the size allocation algorithm is slightly altered: the partition is created at least as big as required to fit the data in,
	// i.e. the data size is an additional minimum size value taken into consideration for the allocation algorithm, similar
	// to and in addition to the SizeMinBytes= value configured above.
	//
	// This option has no effect if the partition it is declared for already exists, i.e. existing data is never overwritten. Note
	// that the data is copied in before the partition table is updated, i.e. before the partition actually is persistently created.
	// This provides robustness: it is guaranteed that the partition either does not exist or exists fully populated; it is not
	// possible that the partition exists but is not or only partially populated.
	//
	// This option cannot be combined with Format= or CopyFiles=.
	//
	// Added in version 246.
	CopyBlocks systemdconf.Value

	// Takes a file system name, such as "ext4", "btrfs", "xfs", "vfat", "erofs", "squashfs" or the special value "swap". If specified
	// and the partition is newly created it is formatted with the specified file system (or as swap device). The file system UUID
	// and label are automatically derived from the partition UUID and label. If this option is used, the size allocation algorithm
	// is slightly altered: the partition is created at least as big as required for the minimal file system of the specified type
	// (or 4KiB if the minimal size is not known).
	//
	// This also takes a special meta value "empty". If specified this is equivalent to specifying "Label=_empty" and "NoAuto=1".
	//
	// This option has no effect if the partition already exists.
	//
	// Similarly to the behaviour of CopyBlocks=, the file system is formatted before the partition is created, ensuring that
	// the partition only ever exists with a fully initialized file system.
	//
	// This option cannot be combined with CopyBlocks=.
	//
	// Added in version 247.
	Format systemdconf.Value

	// Takes a colon-separated triplet in the form "source[:target[:options]]". source is an absolute path which refers to
	// a source file or directory on the host. target is an absolute path in the file system of the newly created partition and formatted
	// file system. options is a comma-separated list of options where each option is in the form "key[=value]".
	//
	// This setting may be used to copy files or directories from the host into the file system that is created due to the Format=
	// option. If CopyFiles= is used without Format= specified explicitly, "Format=" with a suitable default is implied (currently
	// "vfat" for "ESP" and "XBOOTLDR" partitions, and "ext4" otherwise, but this may change in the future). This option may be
	// used multiple times to copy multiple files or directories from host into the newly formatted file system.
	//
	// The target path may be omitted in which case the source path is also used as the target path (relative to the root of the newly
	// created file system). If the source path refers to a directory it is copied recursively.
	//
	// The options may contain the following values:
	//
	// 	fsverity=: May be set to the value "off" (the default if the option is not present) or "copy". If set to "off" then no files
	// 	copied into the filesystem from this source will have fs-verity enabled. If set to "copy" then the fs-verity information
	// 	for each file will be copied from the corresponding source file.
	//
	// 	Added in version 258.
	//
	// This option has no effect if the partition already exists: it cannot be used to copy additional files into an existing partition,
	// it may only be used to populate a file system created anew.
	//
	// The copy operation is executed before the file system is registered in the partition table, thus ensuring that a file system
	// populated this way only ever exists fully initialized.
	//
	// Note that CopyFiles= will skip copying files that are not supported by the target filesystem (e.g symlinks, fifos, sockets
	// and devices on vfat). When an unsupported file type is encountered, systemd-repart will skip copying this file and write
	// a log message about it.
	//
	// Note that systemd-repart does not change the UIDs/GIDs of any copied files and directories. When running systemd-repart
	// as an unprivileged user to build an image of files and directories owned by the same user, you can run systemd-repart in a
	// user namespace with the current user mapped to the root user to make sure the files and directories in the image are owned
	// by the root user.
	//
	// This option cannot be combined with CopyBlocks=.
	//
	// When systemd-repart is invoked with the --copy-source= command line switch the file paths are taken relative to the specified
	// directory. If --copy-source= is not used, but the --image= or --root= switches are used, the source paths are taken relative
	// to the specified root directory or disk image root.
	//
	// Note that when CopyFiles= is used with Format=xfs, xfsprogs 6.17 or newer is required.
	//
	// Note that systemd-repart always excludes the contents of a number of API file systems and temporary directories, namely
	// /proc/, /sys/, /dev/, /tmp/, /run/, and /var/tmp/, as their contents are not expected to be part of a disk image. The directories
	// themselves are still created (empty) in the new file system.
	//
	// When a root partition is populated, the contents below the mount points of any other partitions that are part of the same
	// image are excluded too, so that data belonging to a separate partition is not duplicated into the root file system. For example,
	// if an esp partition is part of the image, the contents of /boot/ and /efi/ are not copied into the root partition.
	//
	// To copy a directory that is excluded by the mount-point rule above, add an explicit CopyFiles= entry for it. For example,
	// "CopyFiles=/boot:/boot" overrides the implicit exclusion and copies /boot/ into the root partition.
	//
	// Added in version 247.
	CopyFiles systemdconf.Value

	// Takes one or more absolute paths, separated by whitespace, each referring to a source file or directory on the host. This
	// setting may be used to exclude files or directories from the host from being copied into the file system when CopyFiles=
	// is used. This option may be used multiple times to exclude multiple files or directories from host from being copied into
	// the newly formatted file system.
	//
	// If the path is a directory and ends with "/", only the directory's contents are excluded but not the directory itself. If
	// the path is a directory and does not end with "/", both the directory and its contents are excluded.
	//
	// ExcludeFilesTarget= is like ExcludeFiles= except that instead of excluding the path on the host from being copied into
	// the partition, it excludes any files and directories from being copied into the given path in the partition.
	//
	// When systemd-repart is invoked with the --image= or --root= command line switches the paths specified are taken relative
	// to the specified root directory or disk image root.
	//
	// Added in version 254.
	ExcludeFiles systemdconf.Value

	// Takes one or more absolute paths, separated by whitespace, each referring to a source file or directory on the host. This
	// setting may be used to exclude files or directories from the host from being copied into the file system when CopyFiles=
	// is used. This option may be used multiple times to exclude multiple files or directories from host from being copied into
	// the newly formatted file system.
	//
	// If the path is a directory and ends with "/", only the directory's contents are excluded but not the directory itself. If
	// the path is a directory and does not end with "/", both the directory and its contents are excluded.
	//
	// ExcludeFilesTarget= is like ExcludeFiles= except that instead of excluding the path on the host from being copied into
	// the partition, it excludes any files and directories from being copied into the given path in the partition.
	//
	// When systemd-repart is invoked with the --image= or --root= command line switches the paths specified are taken relative
	// to the specified root directory or disk image root.
	//
	// Added in version 254.
	ExcludeFilesTarget systemdconf.Value

	// Takes one or more absolute paths, separated by whitespace, each declaring a directory to create within the new file system.
	// Behaviour is similar to CopyFiles=, but instead of copying in a set of files this just creates the specified directories
	// with the default mode of 0755 owned by the root user and group, plus all their parent directories (with the same ownership
	// and access mode). To configure directories with different ownership or access mode, use CopyFiles= and specify a source
	// tree to copy containing appropriately owned/configured directories. This option may be used more than once to create
	// multiple directories. When CopyFiles= and MakeDirectories= are used together the former is applied first. If a directory
	// listed already exists no operation is executed (in particular, the ownership/access mode of the directories is left as
	// is).
	//
	// The primary use case for this option is to create a minimal set of directories that may be mounted over by other partitions
	// contained in the same disk image. For example, a disk image where the root file system is formatted at first boot might want
	// to automatically pre-create /usr/ in it this way, so that the "usr" partition may over-mount it.
	//
	// Consider using systemd-tmpfiles with its --image= option to pre-create other, more complex directory hierarchies (as
	// well as other inodes) with fine-grained control of ownership, access modes and other file attributes.
	//
	// Added in version 249.
	MakeDirectories systemdconf.Value

	// Takes one or more absolute paths, separated by whitespace, each declaring a directory to create within the new file system
	// that is intended to be over-mounted by another file system. Behaviour is similar to MakeDirectories=, but the specified
	// directories are created with an access mode of 0000 and the immutable file attribute (see chattr) set on them, if the file
	// system supports it. This makes the directories unusable unless they are properly over-mounted, so that no files may accidentally
	// be placed in them, for example if the file system that shall be mounted on them is missing. Missing parent directories are
	// created like with MakeDirectories=, i.e. with an access mode of 0755. If a listed directory already exists (for example
	// because it has been created via CopyFiles= or MakeDirectories=), it must be empty, and its access mode is adjusted. The
	// mount nodes are created after all other directories, files and symlinks, hence a mount node must not contain any paths listed
	// in CopyFiles=, MakeDirectories= or MakeSymlinks=. The root directory cannot be used as mount node, and mount nodes cannot
	// be nested. This option may be used more than once.
	//
	// For example, a root file system might use "MakeMountNodes=/usr /home /srv" to create the mount points for the respective
	// partitions.
	//
	// Note that the immutable attribute is only set if the file system is populated by mounting it, as it is not carried over by mkfs
	// when the file system is populated from a staging directory. A staging directory is used if no loop device (or block device
	// partition) is available for the target (for example with --offline=yes), for read-only file systems, and for btrfs file
	// systems with Compression= set. Moreover, if the file system is populated from a staging directory and systemd-repart
	// runs without the CAP_DAC_READ_SEARCH capability, the directories are created with an access mode of 0500 instead of 0000,
	// as mkfs would otherwise be unable to read them.
	//
	// Added in version 263.
	MakeMountNodes systemdconf.Value

	// Takes one or more arguments, separated by whitespace, each declaring a symlink to create within the new file system. Each
	// argument is a pair of symlink source and target paths, separated by a colon. This option may be used more than once to create
	// multiple symlinks. When CopyFiles= and MakeSymlinks= are used together the former is applied first.
	//
	// The primary use case for this option is to create symlinks that need to exist before systemd-tmpfiles is executed. For example,
	// when using systemd-confext, this setting can be used to create symlinks in /var/lib/extensions.mutable to redirect
	// writes to mutable confexts to a custom location.
	//
	// Consider using systemd-tmpfiles with its --image= option to pre-create other symlinks (as well as other inodes) with
	// fine-grained control of ownership, access modes and other file attributes.
	//
	// Added in version 257.
	MakeSymlinks systemdconf.Value

	// Takes one or more absolute paths, separated by whitespace, each declaring a directory that should be a subvolume within
	// the new file system. Each path may optionally be followed by a colon and a list of comma-separated subvolume flags. The following
	// flags are understood:
	//
	// 	+-------------+--------------------------------------+
	// 	|    FLAG     |               PURPOSE                |
	// 	+-------------+--------------------------------------+
	// 	| "ro"        | Make this subvolume read-only.       |
	// 	| "nodatacow" | Disable data CoW for this subvolume. |
	// 	+-------------+--------------------------------------+
	//
	// Note that this option does not create the directories themselves, that can be configured with MakeDirectories= and CopyFiles=.
	//
	// Note that this option only takes effect if the target filesystem supports subvolumes, such as btrfs.
	//
	// Note that this option is only supported in combination with --offline=yes since btrfs-progs 6.12 or newer.
	//
	// Added in version 255.
	Subvolumes systemdconf.Value

	// Takes an absolute path specifying the default subvolume within the new filesystem. Note that this setting does not create
	// the subvolume itself, that can be configured with Subvolumes=.
	//
	// Note that this option only takes effect if the target filesystem supports subvolumes, such as btrfs.
	//
	// Note that this option is only supported in combination with --offline=yes since btrfs-progs 6.12 or newer.
	//
	// Added in version 256.
	DefaultSubvolume systemdconf.Value

	// Takes a path to a mountpoint. Its filesystem's backing device will be replaced with the newly created partition. This works
	// only for btrfs filesystems. This option is ignored for already existing partitions.
	//
	// If after moving the filesystem, an error happens before the writing of the partition table is finished, there will be an
	// attempt to move the filesystem back to its original device. But if that attempt also fails, the filesystem might be living
	// on a partition that does not exist in the partition table and will be lost on reboot. This feature is intended to save initially
	// volatile mounted filesystems into the new disk with no important data, like a live boot system. They might need to be recreated
	// after a failure writing the partition table.
	//
	// This option is not compatible with --offline=yes.
	//
	// Added in version 261.
	BlockDeviceReplace systemdconf.Value

	// If an encrypted partition is created through Encrypt=, and it will stay activated after systemd-repart is done (using
	// BlockDeviceReplace=), then the name of the device mapper volume created will use the name specified by VolumeName=.
	//
	// The value must be a valid filename. If not specified, it will default to the value of VolumeLabel= (which could be derived
	// from Label=) if valid.
	//
	// Added in version 261.
	VolumeName systemdconf.Value

	// Takes one of "off", "key-file", "tpm2" and "key-file+tpm2" (alternatively, also accepts a boolean value, which is mapped
	// to "off" when false, and "key-file" when true). Defaults to "off". If not "off" the partition will be formatted with a LUKS2
	// superblock, before the blocks configured with CopyBlocks= are copied in or the file system configured with Format= is
	// created.
	//
	// The LUKS2 UUID is automatically derived from the partition UUID in a stable fashion. If "key-file" or "key-file+tpm2"
	// is used, a key is added to the LUKS2 superblock, configurable with the --key-file= option to systemd-repart. If "tpm2"
	// or "key-file+tpm2" is used, a key is added to the LUKS2 superblock that is enrolled to the local TPM2 chip, as configured
	// with the --tpm2-device= and --tpm2-pcrs= options to systemd-repart.
	//
	// When used this slightly alters the size allocation logic as the implicit, minimal size limits of Format= and CopyBlocks=
	// are increased by the space necessary for the LUKS2 superblock (see above).
	//
	// This option has no effect if the partition already exists.
	//
	// This option may be combined with Verity=data in order to place the encrypted partition inside a dm-verity protection envelope,
	// see the description of Verity= below.
	//
	// Added in version 247.
	Encrypt systemdconf.Value

	// Takes a boolean argument. The default is "no" if --discard=no is used for the invocation of systemd-repart or if Integrity=inline
	// is set. It is "yes" otherwise.
	//
	// If set to "yes", when creating the LUKS2 superblock for the partition, the "allow-discards" activation flag will be set
	// so that future activations will allow discards by default.
	//
	// This option has no effect if the partition already exists or if Encrypt=off is used.
	//
	// Added in version 261.
	Discard systemdconf.Value

	// Specifies the key derivation function (KDF) to use for LUKS2 encryption keyslots. Takes one of "argon2id", "pbkdf2",
	// or "minimal". If not specified, the default is determined by the cryptsetup library (typically "argon2id"). This option
	// has no effect if Encrypt= is "off".
	//
	// When set to "argon2id" or "pbkdf2", the specified KDF is used with parameters benchmarked by the cryptsetup library. When
	// set to "minimal", PBKDF2 is used with SHA-512, 1000 iterations, and no benchmarking — this is appropriate for high-entropy
	// keys (e.g. generated by a hardware key manager or sealed to a TPM) where the KDF only needs to satisfy the LUKS2 format requirement,
	// not strengthen a weak passphrase.
	//
	// Note that Argon2-based KDFs may require significant memory (up to 1GB) during key derivation. In memory-constrained
	// environments such as kdump with limited crashkernel memory, "minimal" or "pbkdf2" may be more appropriate. When Encrypt=
	// includes "tpm2", the TPM2 keyslot always uses a minimal PBKDF2 configuration regardless of this setting.
	//
	// Added in version 261.
	EncryptKDF systemdconf.Value

	// Registers a custom LUKS2 token in the partition's LUKS2 header at provisioning time. This option may be specified more
	// than once to register multiple tokens. Each invocation adds one token entry. Assigning the empty string clears all previously
	// assigned tokens.
	//
	// The syntax is:
	//
	// 	EncryptAddToken=type[:source:value]
	//
	// The type field is mandatory and specifies the LUKS2 token type name (e.g. "tdx-kbs"). It must be a valid filename component
	// (no "/", no "." or "..") and corresponds to the name of the token handler plugin installed as libcryptsetup-token-type.so.
	//
	// The optional source and value fields supply token-plugin-specific metadata as a JSON object. Two sources are supported:
	//
	// 	"file": The value is a path to a file containing a JSON object with the extra token metadata. Example:
	//
	// 		EncryptAddToken=tdx-kbs:file:/etc/repart/tdx-kbs-token.json
	//
	// 	Added in version 262.
	// 	"data": The value is a Base64-encoded JSON object with the extra token metadata, suitable for embedding directly in the
	// 	configuration file. Example:
	//
	// 		EncryptAddToken=tdx-kbs:data:eyJ0cnVzdGVlLmticy51cmwiOiJodHRwOi8va2JzLXNlcnZpY2U6ODA4MCJ9
	//
	// 	Added in version 262.
	//
	// The extra metadata object must not contain "type" or "keyslots" fields — these are always set by systemd-repart: "type"
	// is taken from the type argument, and "keyslots" is set to the keyslot number created for this partition.
	//
	// This option is supported with all Encrypt= modes except "off". When used with "key-file+tpm2", the token is bound to the
	// key-file keyslot. When used with "tpm2", the token is bound to the TPM2 keyslot.
	//
	// This option has no effect if the partition already exists.
	//
	// Added in version 262.
	EncryptAddToken systemdconf.Value

	// Takes one of "off", "data", "hash" or "signature". Defaults to "off". If set to "off" or "data", the partition is populated
	// with content as specified by CopyBlocks= or CopyFiles=. If set to "hash", the partition will be populated with verity hashes
	// from the matching verity data partition. If set to "signature", the partition will be populated with a JSON object containing
	// a signature of the verity root hash of the matching verity hash partition.
	//
	// A matching verity partition is a partition with the same verity match key (as configured with VerityMatchKey=).
	//
	// If not explicitly configured, the data partition's UUID will be set to the first 128 bits of the verity root hash. Similarly,
	// if not configured, the hash partition's UUID will be set to the final 128 bits of the verity root hash. The verity root hash
	// itself will be included in the output of systemd-repart.
	//
	// This option has no effect if the partition already exists.
	//
	// "data" may be combined with Encrypt=, in which case the partition is first encrypted with LUKS2 and the verity hash data
	// is then generated from the resulting ciphertext, i.e. Verity is the outer protection envelope and LUKS2 the inner. Tools
	// such as systemd-dissect will then set up the dm-verity device first, and open the LUKS2 volume on top of it, so that all encrypted
	// data read is also authenticated via the verity root hash. Note that in this case the verity hashes necessarily cover freshly
	// generated ciphertext, hence the root hash (and thus the default partition UUIDs derived from it) will change on every build,
	// even if the plaintext contents are fully reproducible. Encrypt= may not be combined with "Verity=hash" or "Verity=signature".
	// Since the ciphertext is only generated while the final image is built, Minimize= cannot be used for the hash partition of
	// an encrypted data partition; use SizeMaxBytes= on the data partition to size the hash partition instead.
	//
	// For each unique VerityMatchKey= value, a single verity data partition ("Verity=data") and a single verity hash partition
	// ("Verity=hash") must be defined.
	//
	// Added in version 252.
	Verity systemdconf.Value

	// Takes a short, user-chosen identifier string. This setting is used to find sibling verity partitions for the current verity
	// partition. See the description for Verity=.
	//
	// Added in version 252.
	VerityMatchKey systemdconf.Value

	// Configures the data block size of the generated verity hash partition. Must be between 512 and 4096 bytes and must be a power
	// of 2. Defaults to the sector size if configured explicitly, or the underlying block device sector size, or 4K if systemd-repart
	// is not operating on a block device.
	//
	// Added in version 255.
	VerityDataBlockSizeBytes systemdconf.Value

	// Configures the hash block size of the generated verity hash partition. Must be between 512 and 4096 bytes and must be a power
	// of 2. Defaults to the sector size if configured explicitly, or the underlying block device sector size, or 4K if systemd-repart
	// is not operating on a block device.
	//
	// Added in version 255.
	VerityHashBlockSizeBytes systemdconf.Value

	// Takes a boolean argument. If specified the partition is marked for removal during a factory reset operation. This functionality
	// is useful to implement schemes where images can be reset into their original state by removing partitions and creating
	// them anew. Defaults to off.
	//
	// Added in version 245.
	FactoryReset systemdconf.Value

	// Configures the 64-bit GPT partition flags field to set for the partition when creating it. This option has no effect if the
	// partition already exists. If not specified, the flags value is set to all zeroes, except for the three bits that can also
	// be configured via NoAuto=, ReadOnly= and GrowFileSystem=; see below for details on the defaults for these three flags.
	// Specify the flags value in hexadecimal (by prefixing it with "0x"), binary (prefix "0b") or decimal (no prefix).
	//
	// Added in version 249.
	Flags systemdconf.Value

	// Configures the No-Auto, Read-Only and Grow-File-System partition flags (bit 63, 60 and 59) of the partition table entry,
	// as defined by the UAPI.2 Discoverable Partitions Specification. Only available for partition types supported by the
	// specification. This option is a friendly way to set bits 63, 60 and 59 of the partition flags value without setting any of
	// the other bits, and may be set via Flags= too, see above.
	//
	// If Flags= is used in conjunction with one or more of NoAuto=/ReadOnly=/GrowFileSystem= the latter control the value of
	// the relevant flags, i.e. the high-level settings NoAuto=/ReadOnly=/GrowFileSystem= override the relevant bits of
	// the low-level setting Flags=.
	//
	// Note that the three flags affect only automatic partition mounting, as implemented by systemd-gpt-auto-generator or
	// the --image= option of various commands (such as systemd-nspawn). It has no effect on explicit mounts, such as those done
	// via mount or fstab.
	//
	// If both bit 60 and 59 are set for a partition (i.e. the partition is marked both read-only and marked for file system growing)
	// the latter is typically without effect: the read-only flag takes precedence in most tools reading these flags, and since
	// growing the file system involves writing to the partition it is consequently ignored.
	//
	// NoAuto= defaults to off. ReadOnly= defaults to on for Verity partition types, and off for all others. GrowFileSystem=
	// defaults to on for all partition types that support it, except if the partition is marked read-only (and thus effectively,
	// defaults to off for Verity partitions).
	//
	// Added in version 249.
	NoAuto systemdconf.Value

	// Configures the No-Auto, Read-Only and Grow-File-System partition flags (bit 63, 60 and 59) of the partition table entry,
	// as defined by the UAPI.2 Discoverable Partitions Specification. Only available for partition types supported by the
	// specification. This option is a friendly way to set bits 63, 60 and 59 of the partition flags value without setting any of
	// the other bits, and may be set via Flags= too, see above.
	//
	// If Flags= is used in conjunction with one or more of NoAuto=/ReadOnly=/GrowFileSystem= the latter control the value of
	// the relevant flags, i.e. the high-level settings NoAuto=/ReadOnly=/GrowFileSystem= override the relevant bits of
	// the low-level setting Flags=.
	//
	// Note that the three flags affect only automatic partition mounting, as implemented by systemd-gpt-auto-generator or
	// the --image= option of various commands (such as systemd-nspawn). It has no effect on explicit mounts, such as those done
	// via mount or fstab.
	//
	// If both bit 60 and 59 are set for a partition (i.e. the partition is marked both read-only and marked for file system growing)
	// the latter is typically without effect: the read-only flag takes precedence in most tools reading these flags, and since
	// growing the file system involves writing to the partition it is consequently ignored.
	//
	// NoAuto= defaults to off. ReadOnly= defaults to on for Verity partition types, and off for all others. GrowFileSystem=
	// defaults to on for all partition types that support it, except if the partition is marked read-only (and thus effectively,
	// defaults to off for Verity partitions).
	//
	// Added in version 249.
	ReadOnly systemdconf.Value

	// Configures the No-Auto, Read-Only and Grow-File-System partition flags (bit 63, 60 and 59) of the partition table entry,
	// as defined by the UAPI.2 Discoverable Partitions Specification. Only available for partition types supported by the
	// specification. This option is a friendly way to set bits 63, 60 and 59 of the partition flags value without setting any of
	// the other bits, and may be set via Flags= too, see above.
	//
	// If Flags= is used in conjunction with one or more of NoAuto=/ReadOnly=/GrowFileSystem= the latter control the value of
	// the relevant flags, i.e. the high-level settings NoAuto=/ReadOnly=/GrowFileSystem= override the relevant bits of
	// the low-level setting Flags=.
	//
	// Note that the three flags affect only automatic partition mounting, as implemented by systemd-gpt-auto-generator or
	// the --image= option of various commands (such as systemd-nspawn). It has no effect on explicit mounts, such as those done
	// via mount or fstab.
	//
	// If both bit 60 and 59 are set for a partition (i.e. the partition is marked both read-only and marked for file system growing)
	// the latter is typically without effect: the read-only flag takes precedence in most tools reading these flags, and since
	// growing the file system involves writing to the partition it is consequently ignored.
	//
	// NoAuto= defaults to off. ReadOnly= defaults to on for Verity partition types, and off for all others. GrowFileSystem=
	// defaults to on for all partition types that support it, except if the partition is marked read-only (and thus effectively,
	// defaults to off for Verity partitions).
	//
	// Added in version 249.
	GrowFileSystem systemdconf.Value

	// Configures the suffix to append to split artifacts when the --split option of systemd-repart is used. Simple specifier
	// expansion is supported, see below. Defaults to "%t". To disable split artifact generation for a partition, set SplitName=
	// to "-".
	//
	// Added in version 252.
	SplitName systemdconf.Value

	// Configures the suffix to append to the manifest file written for the partition when the --manifest option of systemd-repart
	// is used. The manifest describes the file system tree the partition was populated with (via CopyFiles=, MakeDirectories=,
	// MakeMountNodes=, MakeSymlinks=), in the UAPI.16 File Manifest format, i.e. what systemd-manifest would generate for
	// the tree. Simple specifier expansion is supported, see below, the same specifiers as for SplitName= are understood. Defaults
	// to "%t". To disable manifest generation for a partition, set ManifestName= to "-".
	//
	// Added in version 263.
	ManifestName systemdconf.Value

	// Takes one of "off", "best", and "guess" (alternatively, also accepts a boolean value, which is mapped to "off" when false,
	// and "best" when true). Defaults to "off". If set to "best", the partition will have the minimal size required to store the
	// sources configured with CopyFiles=. "best" is currently only supported for read-only filesystems and btrfs. If set to
	// "guess", the partition is created at least as big as required to store the sources configured with CopyFiles=. Note that
	// unless the filesystem is a read-only filesystem or btrfs, systemd-repart will have to populate the filesystem twice to
	// guess the minimal required size, so enabling this option might slow down repart when populating large partitions.
	//
	// Added in version 253.
	Minimize systemdconf.Value

	// Specifies where and how the partition should be mounted. Takes at least one and at most two fields separated with a colon
	// (":"). The first field specifies where the partition should be mounted. The second field specifies extra mount options
	// to append to the default mount options. These fields correspond to the second and fourth column of the fstab format. As a
	// colon is used for separating fields, each field needs to be quoted when it contains colons. E.g.
	//
	// 	MountPoint="/path/with:colon":"zstd:1,noatime,lazytime"
	//
	// This setting may be specified multiple times to mount the partition multiple times. This can be used to add mounts for different
	// btrfs subvolumes located on the same btrfs partition.
	//
	// Note that this setting is only taken into account when --generate-fstab= is specified on the systemd-repart command line.
	//
	// Added in version 256.
	MountPoint systemdconf.Value

	// Specifies how the encrypted partition should be set up. Takes at least one and at most four fields separated with a colon
	// (":"). The first field specifies the encrypted volume name under /dev/mapper/. If not specified, "luks-UUID" will be
	// used where "UUID" is the LUKS UUID. The second field specifies the keyfile to use following the same format as specified
	// in crypttab. The third field specifies a comma-delimited list of crypttab options. These three fields correspond to the
	// first, third and fourth column of the crypttab format. The fourth field contains extra options, which are not directly
	// reflected to crypttab options. Currently, the only supported extra option is fixate-volume-key. When specified, the
	// volume key hash will be taken upon LUKS volume formatting and the result will be added to the list of crypttab options, i.e.
	// fixate-volume-key=expected-hash will be added to the fourth column of the generated crypttab.
	//
	// Note that this setting is only taken into account when --generate-crypttab= is specified on the systemd-repart command
	// line. As the crypttab with the expected hashes can only be generated after LUKS volumes are formatted, the crypttab itself
	// cannot be put to the generated volume.
	//
	// Added in version 256.
	EncryptedVolume systemdconf.Value

	// Configures the list of PCRs to use for LUKS2 volumes configured with the Encrypt=tpm2 setting in partition files. This
	// option take the same parameters as the similarly named options to systemd-cryptenroll and have the same effect on partitions
	// where TPM2 enrollment is requested. This option will be overridden by the global --tpm2-pcrs= option.
	//
	// Added in version 259.
	TPM2PCRs systemdconf.Value

	// Configures the policy reference to bind the signed PCR policy to for LUKS2 volumes configured with the Encrypt=tpm2 setting
	// in partition files. Takes the same parameter as the --tpm2-public-key-policyref= option of systemd-cryptenroll and
	// has the same effect on partitions where TPM2 enrollment is requested. For example, set it to "initrd" to only allow unlocking
	// the partition from the initrd, given the PCR signatures for that policy reference were created with --sign-initrd-pcrs
	// of ukify. The setting has no effect if no PCR public key is used. This option will be overridden by the global --tpm2-public-key-policyref=
	// option.
	//
	// Added in version 263.
	TPM2PublicKeyPolicyRef systemdconf.Value

	// Takes a file system path. This path must be absolute, otherwise the option is ignored. Configures the encryption key to
	// use when setting up LUKS2 volumes configured with the Encrypt=key-file setting in partition files. Please refer to the
	// documentation of --key-file= for more details. This option will be overridden by the global --key-file= option.
	//
	// Added in version 259.
	KeyFile systemdconf.Value

	// Enable integrity checking for the partition. Currently, the only supported option is Integrity=inline which enables
	// authenticated disk encryption for LUKS2 devices. The option requires Encrypt= setting and can only be used in online image
	// build. Defaults to "off", i.e. integrity protection is disabled.
	//
	// Note: authenticated disk encryption is considered EXPERIMENTAL by cryptsetup.
	//
	// Added in version 260.
	Integrity systemdconf.Value

	// Specify the integrity algorithm to be used for integrity verification. For Integrity=inline the supported values are:
	// "hmac-sha1", "hmac-sha256"(default), and "hmac-sha512".
	//
	// Added in version 260.
	IntegrityAlgorithm systemdconf.Value

	// Specifies the compression algorithm to use for the filesystem configured with Format=. Takes a single argument specifying
	// the compression algorithm.
	//
	// Note that this setting is only taken into account when the filesystem configured with Format= supports compression ( btrfs,
	// squashfs, erofs). Here's an incomplete list of compression algorithms supported by the filesystems known to systemd-repart:
	//
	// 	+-------------+--------------------------------+---------------+
	// 	| FILE SYSTEM |     COMPRESSION ALGORITHMS     | DOCUMENTATION |
	// 	+-------------+--------------------------------+---------------+
	// 	| squashfs    | gzip, lzo, lz4, xz, zstd, lzma | mksquashfs    |
	// 	| erofs       | lz4, lz4hc, lzma, deflate,     | mkfs.erofs    |
	// 	|             | libdeflate, zstd               |               |
	// 	| btrfs       | zlib, lzo, zstd                | mkfs.btrfs    |
	// 	+-------------+--------------------------------+---------------+
	//
	// Added in version 257.
	Compression systemdconf.Value

	// Specifies the compression level to use for the filesystem configured with Format=. Takes a single argument specifying
	// the compression level to use for the configured compression algorithm. The possible compression levels and their meaning
	// are filesystem specific (refer to the filesystem's documentation for the exact meaning of a particular compression level).
	//
	// Note that this setting is only taken into account when the filesystem configured with Format= supports compression and
	// the Compression= setting is configured explicitly.
	//
	// Added in version 257.
	CompressionLevel systemdconf.Value

	// Takes a partition definition name, such as "10-esp". If specified, systemd-repart will avoid creating this partition
	// and instead prefer to partially merge the two definitions. However, depending on the existing layout of partitions on
	// disk, systemd-repart may be forced to fall back onto un-merging the definitions and using them as originally written,
	// potentially creating this partition. Specifically, systemd-repart will fall back if this partition is found to already
	// exist on disk, or if the target partition already exists on disk but is too small, or if it cannot allocate space for the merged
	// partition for some other reason.
	//
	// The following fields are merged into the target definition in the specified ways: Weight= and PaddingWeight= are simply
	// overwritten; SizeMinBytes= and PaddingMinBytes= use the larger of the two values; SizeMaxBytes= and PaddingMaxBytes=
	// use the smaller value; and CopyFiles=, ExcludeFiles=, ExcludeFilesTarget=, MakeDirectories=, and Subvolumes= are
	// concatenated.
	//
	// Usage of this option in combination with CopyBlocks=, Encrypt=, or Verity= is not supported. The target definition cannot
	// set these settings either. A definition cannot simultaneously be a supplement and act as a target for some other supplement
	// definition. A target cannot have more than one supplement partition associated with it.
	//
	// For example, distributions can use this to implement $BOOT as defined in the UAPI.1 Boot Loader Specification. Distributions
	// may prefer to use the ESP as $BOOT whenever possible, but to adhere to the spec XBOOTLDR must sometimes be used instead. So,
	// they should create two definitions: the first defining an ESP big enough to hold just the bootloader, and a second for the
	// XBOOTLDR that's sufficiently large to hold kernels and configured as a supplement for the ESP. Whenever possible, systemd-repart
	// will try to merge the two definitions to create one large ESP, but if that's not allowable due to the existing conditions
	// on disk a small ESP and a large XBOOTLDR will be created instead.
	//
	// As another example, distributions can also use this to seamlessly share a single /home partition in a multi-boot scenario,
	// while preferring to keep /home on the root partition by default. Having a /home partition separated from the root partition
	// entails some extra complexity: someone has to decide how to split the space between the two partitions. On the other hand,
	// it allows a user to share their home area between multiple installed OSs (i.e. via systemd-homed.service). Distributions
	// should create two definitions: the first for a root partition that takes up some relatively small percentage of the disk,
	// and the second as a supplement for the first to create a /home partition that takes up all the remaining free space. On first
	// boot, if systemd-repart finds an existing /home partition on disk, it'll un-merge the definitions and create just a small
	// root partition. Otherwise, the definitions will be merged and a single large root partition will be created.
	//
	// Added in version 257.
	SupplementFor systemdconf.Value

	// Takes a boolean argument. If enabled will set the user.validatefs.gpt_label, user.validatefs.gpt_type_uuid and user.validatefs.mount_point
	// extended attributes on the root inode of the formatted file system to the partition labels, partition type UUIDs and the
	// intended mount point for the file system. Defaults to on if Format= is used and the specified argument is neither "swap"
	// nor "vfat".
	//
	// These extended attributes are read by systemd-validatefs@.service and may encode constraints on mounted file systems
	// that must be fulfilled for the system to successfully boot. This is particular important in systemd-gpt-auto-generator
	// scenarios, which puts together the mount hierarchy from untrusted data from the GPT partition table. As these extended
	// attributes are stored inside the file system, they are typically authenticated as part of the file system (assuming it
	// is contained in protected volume; i.e. LUKS or dm-verity), and hence may be used to securely validate the matching partition
	// table fields. The same constraints are also enforced when the partitions are mounted as part of a disk image, for example
	// via systemd-dissect or systemd-nspawn. Note that this means that a file system generated with this option enabled cannot
	// be used as bare file system image without partition table anymore, since its GPT constraints cannot be fulfilled then.
	//
	// Added in version 258.
	AddValidateFS systemdconf.Value

	// Controls the sector size for any file system, LUKS volume or Verity volume formatted on this partition. Expects a power
	// of 2 as value, and must be equal or larger than 512. Typically it's recommended to set the file system sector size to 4096,
	// even on 512 sector disks (and in particular for images that are only ever intended to be stored as file on disks), in order
	// to optimize performance. However, for compatibility with foreign operating systems or firmware it might be advisable
	// to use the native sector size of the backing disk.
	//
	// If unspecified and operating on a block device, defaults to the native sector size of the device. If unspecified and operating
	// on a disk image file defaults to 4096.
	//
	// Regardless of what is configured here, or which default is picked, the file system sector size is always increased to be
	// equal or larger than the disk sector size.
	//
	// Added in version 258.
	FileSystemSectorSize systemdconf.Value
}
