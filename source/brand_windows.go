package main

var brandIcon uintptr

func loadBrandIcon() {
	instance := call(kernel, "GetModuleHandleW", 0)
	// Group icon 101 is compiled into the PE resource directory.
	brandIcon = u("LoadIconW", instance, 101)
	if brandIcon == 0 {
		brandIcon = u("LoadIconW", 0, 32512)
	}
}
