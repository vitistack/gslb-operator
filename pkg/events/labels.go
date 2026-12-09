package events

import "slices"

type Label string

// pkg/events/labels.go
type Labels map[Label][]string

func (l Labels) With(key Label, values ...string) Labels {
	for _, v := range values {
		if v != "" {
			l[key] = append(l[key], v)
		}
	}
	return l
}

type Labeler interface{ Labels() Labels }

type Selector struct {
	Match map[Label][]string `json:"match,omitempty"`
}

func (s Selector) Matches(e *Event) bool {
	if len(s.Match) == 0 {
		return true
	}

	var eventLabels Labels
	if l, ok := e.Payload.(Labeler); ok {
		eventLabels = l.Labels()
	}

	for label, want := range s.Match {
		have, ok := eventLabels[label]
		if !ok {
			continue
		}

		if !slices.ContainsFunc(have, func(v string) bool { return slices.Contains(want, v) }) {
			return false
		}
	}

	return true
}
