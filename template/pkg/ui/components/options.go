package components

// Option is one choice an options endpoint returns: its submitted value and
// the label shown (empty for a datalist suggestion, where the value is the
// label), and in a <select> the heading it's listed under, if any.
type Option struct {
	Value string
	Label string
	Group string
}

// optionGroup is a run of options under one heading ("" for none).
type optionGroup struct {
	name string
	opts []Option
}

// groupOptions splits opts into runs of the same Group, in order, so each
// run can be one <optgroup>: callers list options grouped already.
func groupOptions(opts []Option) []optionGroup {
	var groups []optionGroup
	for _, o := range opts {
		if n := len(groups); n > 0 && groups[n-1].name == o.Group {
			groups[n-1].opts = append(groups[n-1].opts, o)
			continue
		}
		groups = append(groups, optionGroup{name: o.Group, opts: []Option{o}})
	}
	return groups
}
