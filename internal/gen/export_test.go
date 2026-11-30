package gen

// DocEventScopes returns each documented top-level event's scopes, normalised.
func DocEventScopes(s *Sources) map[string][]string {
	name := scopeNamer(s)
	out := map[string][]string{}
	for _, e := range s.Events {
		if e.Subtype == "" {
			out[e.Name] = mapStrings(e.Scopes, name)
		}
	}
	return out
}

// ReferencedScopes returns every scope a method or event names, normalised and sorted.
func ReferencedScopes(s *Sources) []string {
	name := scopeNamer(s)
	var all []string
	for _, m := range s.Methods {
		for _, l := range m.Scopes {
			all = append(all, mapStrings(l, name)...)
		}
	}
	for _, e := range s.Events {
		all = append(all, mapStrings(e.Scopes, name)...)
	}
	return sortedCopy(all)
}

// KnownScope reports whether name has a scope page.
func KnownScope(s *Sources, name string) bool {
	for _, sc := range s.Scopes {
		if sc.Name == name {
			return true
		}
	}
	return false
}
