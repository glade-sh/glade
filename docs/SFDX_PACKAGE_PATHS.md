# Salesforce DX package directory paths

Glade normalizes separators in `packageDirectories[].path` when it reads
`sfdx-project.json`. Package roots resolve relative to the project root, and
the same paths identify the source that each package owns. `glade config init`
copies the normalized paths into `glade.yml`.

Project builds report a missing declared directory as a configuration error,
including when the directory belongs to a non-default package. Metadata
inspection can still read the source in existing directories. Managed package
dependencies use their own declarations and available source or metadata.

On Linux, Salesforce CLI 2.162.7 with `sf project generate manifest --metadata
ApexClass --json` generated the same manifest for the JSON paths
`"modules/core"`, `"modules\\core"`, and `"modules\\core/staging\\..\\"`. All
three found the same synthetic Apex class. The command returned
`MissingPackageDirectoryError` for missing default and non-default directories,
including a non-default path with mixed separators. `sf project convert source`
also converted the class under the backslash path and rejected a missing
non-default directory.
