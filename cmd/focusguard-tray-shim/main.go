// Transitional no-op shim emitted as focusguard-tray.exe ONLY inside the
// GoReleaser release archive. Pre-v0.29.0 daemons still list
// focusguard-tray.exe in siblingBinaries() and fail-fast during Web UI
// self-update if the archive omits it. New daemons remove the shim via
// update.CleanupStale immediately after upgrading.
//
// Safe to delete once upgrades from v0.28.x are no longer supported.
package main

func main() {}
