package events

import "github.com/vitistack/gslb-operator/pkg/events"

// TODO: evaluate if reflection could be used for this purpose
const (
	// GSLB events.Labels
	LabelMemberOf   events.Label = "memberOf"
	LabelDatacenter events.Label = "datacenter"

	// DNS events.Labels
	LabelView   events.Label = "view"
	LabelServer events.Label = "server"
	LabelZone   events.Label = "zone"
)
