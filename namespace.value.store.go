package lockstep

// NamespaceStore is a view into a parent StateStore
// where all keys are prefixed with a namespace
type NamespaceStore struct {
	parent StateStore
	prefix string
}

// Get reads a value from the namespaced store
func (n *NamespaceStore) Get(key string) (any, bool) {
	key = n.prefix + key
	return n.parent.Get(key)
}

// Set writes a value to the namespaced store
func (n *NamespaceStore) Set(key string, value any) {
	key = n.prefix + key
	n.parent.Set(key, value)
}

// Namespace returns a new namespaced view (not nested)
func (s *NamespaceStore) Namespace(name string) StateStore {
	return &NamespaceStore{
		parent: s.parent,
		prefix: name + ".",
	}
}
