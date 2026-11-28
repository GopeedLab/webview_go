//go:build linux
// +build linux

package webview

/*
#include <dlfcn.h>

static int check_webview_available() {
  // The unversioned names only exist where the development files are
  // installed; runtime-only systems expose WebKitGTK by its soname.
  const char *lib_names[] = {
      "libwebkit2gtk-4.1.so", "libwebkit2gtk-4.1.so.0",
      "libwebkit2gtk-4.0.so", "libwebkit2gtk-4.0.so.0"};
  size_t i;
  for (i = 0; i < sizeof(lib_names) / sizeof(lib_names[0]); i++) {
    void *lib = dlopen(lib_names[i], RTLD_LAZY);
    if (lib) { dlclose(lib); return 1; }
  }
  return 0;
}
*/
import "C"

// IsAvailable checks whether the required webkit2gtk runtime library is
// present on this system by attempting to dlopen it.
func IsAvailable() bool {
	return C.check_webview_available() != 0
}
