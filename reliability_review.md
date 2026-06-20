# Reliability Review - Container Device Interface (CDI)

## Executive Summary
The Container Device Interface (CDI) is a specification and implementation for container runtimes to support third-party devices by performing OCI specification transformations. It is used by major container runtimes like Podman, Docker, and CRI-O to enable hardware acceleration (e.g., GPUs, FPGAs) in containers.

The overall reliability posture of the CDI implementation has some significant gaps, particularly regarding input validation and filesystem interactions. While the core specification is well-defined, the reference implementation in this repository lacks robust defenses against malicious or malformed CDI Spec files.

**Defects Found:**
- **Critical:** 1 (Arbitrary File Write/Delete via Path Traversal)
- **High:** 2 (Host File Exposure via Mount/Device Traversal, Arbitrary Command Execution via Hook Path)
- **Medium:** 1 (Resource Access via Symlink Following)

The single worst production risk is the **Arbitrary File Write/Delete** vulnerability in the `Cache.WriteSpec` and `Cache.RemoveSpec` functions, which allows a caller with access to the CDI API to write or delete any file on the host system that the process has permissions for.

---

## Findings

### 1. Arbitrary File Write/Delete via Path Traversal
**File, function, exact line numbers:**
- `pkg/cdi/cache.go`, `Cache.WriteSpec`, lines 284-313
- `pkg/cdi/cache.go`, `Cache.RemoveSpec`, lines 315-339

**Precondition Analysis:**
1. **Who can trigger this?** Any local process or user with access to call the `Cache.WriteSpec` or `Cache.RemoveSpec` methods on a CDI `Cache` instance. In a typical container runtime environment, this would be the runtime itself (running as root).
2. **Is this enabled by default?** Yes, these are public methods intended for managing CDI specs.
3. **Are there existing controls?** No. The code uses `filepath.Join(specDir, name)` without validating that `name` does not contain parent directory references (`../`).
4. **Is this documented as intentional?** No.

**Production Scenario:**
An attacker who manages to influence the `name` parameter passed to `WriteSpec` (e.g., through a higher-level API that doesn't sanitize the name) can overwrite critical host files like `/etc/shadow` or delete arbitrary files, leading to a full system compromise or denial of service.

**Root cause code snippet:**
```go
func (c *Cache) WriteSpec(raw *cdi.Spec, name string) error {
    // ...
    specDir, prio = c.highestPrioritySpecDir()
    // ...
    path = filepath.Join(specDir, name) // Vulnerable Join
    // ...
    return spec.write(true)
}
```

**Exact reproduction steps:**
Run the test in `pkg/cdi/traversal_test.go`:
```bash
go test -v -run TestPathTraversal ./pkg/cdi/
```

**Recommended fix:**
Validate that the `name` parameter is a clean, base filename without any directory components.
```go
if name != filepath.Base(name) || strings.Contains(name, "..") {
    return errors.New("invalid spec name")
}
```

**Effort to fix:** Low

---

### 2. Host File Exposure via Mount or Device Traversal
**File, function, exact line numbers:**
- `pkg/cdi/container-edits.go`, `(*Mount).Validate`, lines 514-522
- `pkg/cdi/container-edits.go`, `(*DeviceNode).Validate`, lines 472-495

**Precondition Analysis:**
1. **Who can trigger this?** A user who can provide a CDI Spec file to the system (e.g., by dropping it into `/etc/cdi`).
2. **Is this enabled by default?** Yes, CDI automatically loads specs from default directories.
3. **Are there existing controls?** No. The `Validate` functions only check if paths are non-empty.
4. **Is this documented as intentional?** No.

**Production Scenario:**
An external user with the ability to provide a CDI Spec file can define a mount or device node with a `ContainerPath` or `Path` like `../../etc/shadow`. When this device is injected into a container, the OCI spec will contain this path. Some runtimes might not properly sanitize this, potentially allowing the container to access or overwrite sensitive host files via the mount point or device node.

**Root cause code snippet:**
```go
func (m *Mount) Validate() error {
    // ...
	if m.ContainerPath == "" {
		return errors.New("invalid mount, empty container path")
	}
	return nil
}
```

**Exact reproduction steps:**
Run the test in `pkg/cdi/path_validation_test.go`:
```bash
go test -v -run TestPathValidation ./pkg/cdi/
```

**Recommended fix:**
Ensure all container-side paths are absolute and do not contain `..` elements.
```go
if !filepath.IsAbs(path) || strings.Contains(path, "..") {
    return errors.New("invalid container path")
}
```

**Effort to fix:** Low

---

### 3. Arbitrary Command Execution via Hook Path
**File, function, exact line numbers:**
- `pkg/cdi/container-edits.go`, `(*Hook).Validate`, lines 498-509

**Precondition Analysis:**
1. **Who can trigger this?** A user who can provide a CDI Spec file.
2. **Is this enabled by default?** Yes.
3. **Are there existing controls?** No. `Hook.Validate` only checks if the path is non-empty.
4. **Is this documented as intentional?** The CDI [SPEC.md](SPEC.md) states: "path MUST be absolute." However, the implementation does not enforce this.

**Production Scenario:**
A CDI Spec can specify a hook with a relative path. If the runtime executes this hook without resolving it against a trusted root, it might execute an unintended binary from the runtime's working directory.

**Root cause code snippet:**
```go
func (h *Hook) Validate() error {
    // ...
	if h.Path == "" {
		return fmt.Errorf("invalid hook %q with empty path", h.HookName)
	}
    // ...
```

**Exact reproduction steps:**
Run the test in `pkg/cdi/path_validation_test.go`:
```bash
go test -v -run TestPathValidation ./pkg/cdi/
```

**Recommended fix:**
Enforce that the hook `Path` is absolute, as required by the specification.
```go
if !filepath.IsAbs(h.Path) {
    return fmt.Errorf("hook path %q must be absolute", h.Path)
}
```

**Effort to fix:** Low

---

### 4. Resource Access via Symlink Following
**File, function, exact line numbers:**
- `pkg/cdi/spec-dirs.go`, `scanSpecDirs`, lines 71-112

**Precondition Analysis:**
1. **Who can trigger this?** A user with write access to a CDI Spec directory (e.g., `/var/run/cdi`).
2. **Is this enabled by default?** Yes.
3. **Are there existing controls?** No. CDI uses `os.ReadFile` which follows symlinks.
4. **Is this documented as intentional?** No.

**Production Scenario:**
An attacker with limited access to the host can create a symlink in `/var/run/cdi` pointing to a sensitive file elsewhere on the system (e.g., a CDI spec file owned by another user). CDI will load this file, potentially leading to unauthorized device access or configuration leakage.

**Root cause code snippet:**
```go
spec, err = ReadSpec(path, priority) // ReadSpec calls os.ReadFile(path)
```

**Exact reproduction steps:**
Run the test in `pkg/cdi/symlink_test.go`:
```bash
go test -v -run TestSymlinkFollowing ./pkg/cdi/
```

**Recommended fix:**
Check if the file is a symlink and decide whether to follow it or not. Ideally, only regular files should be loaded from spec directories.

**Effort to fix:** Medium

---

## Remediation Roadmap

| Timeline | Action | Risk Reduced |
|---|---|---|
| 24-48h | Implement path sanitization in `Cache.WriteSpec` and `Cache.RemoveSpec`. | Prevents arbitrary host file write/delete. |
| 2 weeks | Add robust path validation to `Mount`, `DeviceNode`, and `Hook`. | Prevents container escape and unauthorized command execution. |
| 90 days | Implement secure spec loading that handles symlinks and validates spec ownership/permissions. | Reduces risk of local privilege escalation and information leakage. |

---

## What Was Investigated and Ruled Out
- **No hardcoded secrets found:** Investigated the codebase for hardcoded credentials or tokens and found none.
- **Race conditions in Injection:** Investigated `InjectDevices` for concurrent access issues. The `Cache` uses a `sync.Mutex` which protects the internal maps during refresh and injection.
- **Weak Cryptography:** No cryptographic operations were found in the core logic.
- **Numeric Overflow:** Checked numeric inputs in `DeviceNode` (major/minor numbers); they are stored as `int64` and handled safely by the OCI injection logic.
