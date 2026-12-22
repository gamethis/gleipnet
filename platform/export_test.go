package platform

// ResetForTest empties the registry and returns a function that restores it.
func ResetForTest() (restore func()) {
	mu.Lock()
	saved := registry
	registry = map[string]Descriptor{}
	mu.Unlock()
	return func() {
		mu.Lock()
		registry = saved
		mu.Unlock()
	}
}
