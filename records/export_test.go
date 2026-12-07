package records

// CoreNumbered is the core's frozen numbered migrations, for tests that
// build the database a numbered release left.
func CoreNumbered(engine string) []Migration { return numbered(engine) }

// StorePlugins is s's installed plugins, in installation order.
func StorePlugins(s *Store) []Plugin { return s.plugins }
