# PA-A.2 item 5 — isolated contracts
Owner authorization: same-artifact authenticated reinstall only; old P-A.1 files unchanged. No release.

Microsoft primary references and applicability:
- https://learn.microsoft.com/powershell/module/microsoft.powershell.security/get-acl — use owner and DACL for files and HKLM ownership record.
- https://learn.microsoft.com/windows/win32/fileio/file-security-and-access-rights — protected layout and inherited file permissions; guard verifies actual ACL rather than assuming inheritance.
- https://learn.microsoft.com/windows/win32/fileio/reparse-point-operations — deny reparse attributes.
- https://learn.microsoft.com/windows/win32/api/fileapi/ns-fileapi-by_handle_file_information — inspect link count on opened file before hashing it.
- https://learn.microsoft.com/powershell/module/microsoft.powershell.utility/get-filehash — SHA-256 for content identity.
- https://learn.microsoft.com/windows/win32/menurc/adding-deleting-and-replacing-resources — resource update copies exact PE resources to a clean build, check text section and parity.
Engineering decisions specific to ZEUVORYX (not Microsoft certification or a Microsoft-mandated manifest format): derive expected fixed root from Program Files; protected HKLM marker includes exact manifest SHA and root and uninstaller hashes; reject unknown inventory and same-artifact-only upgrade; independently pin new in-run EXE and preserve all remaining historical hashes. These protect the approved asset boundary. No bypass of PowerShell execution policy; policy refusal blocks setup.
Preflight tests control deliberately created Windows fixtures; not proof of the installer or of log ACL on installed user profiles. Threat scope: standard local user and accidental/tampered tree; cannot attest against another malicious administrator or kernel-level actor controlling registry/ACL and filesystem during setup.

The registry ACL is obtained using explicit Registry64 and RegistryKey.GetAccessControl; https://learn.microsoft.com/dotnet/api/microsoft.win32.registrykey.openbasekey?view=netframework-4.8 . First run 52098721630: pin negative and copied-manifest fake-directory refusal passed, positive failed obtaining registry ACL via provider. Correction targets registry ACL retrieval only, not rights checks.

Run 52098908823: explicit registry ACL retrieval succeeded, then inherited marker ACL allowed an unexpected writable principal; force refusal. Seal only the dedicated installer-created marker with exact owner and protected DACL (Administrators/SYSTEM full, Users read); Check remains read-only and refuses unsanitized marker. Microsoft https://learn.microsoft.com/dotnet/api/microsoft.win32.registrykey.setaccesscontrol and https://learn.microsoft.com/dotnet/api/system.security.accesscontrol.registrysecurity.setaccessrule . No protection policy changed.
