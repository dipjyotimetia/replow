// THROWAWAY M0 spike test hook. Compiled only into this package's tests.
package snapshot

// SetCrashHook installs a callback invoked at named staging points so a
// child test process can exit abruptly mid-write.
func SetCrashHook(f func(point string)) { crashHook = f }
