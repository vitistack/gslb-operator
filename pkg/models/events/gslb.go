package events

import (
	"fmt"

	"github.com/slack-go/slack"
	"github.com/vitistack/gslb-operator/pkg/events"
	"github.com/vitistack/gslb-operator/pkg/models/service"
)

type GSLBServiceEvent interface {
	GetMemberOf() string
}

// gslb:service:up
type GSLBServiceUpEvent struct {
	NewActive service.GSLBService
}

func (e GSLBServiceUpEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBServiceUpEvent) GetMemberOf() string {
	return e.NewActive.MemberOf
}

func (e GSLBServiceUpEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, ":white_check_mark: Service Up", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.NewActive.MemberOf, false, false),
			nil, nil,
		),
		serviceFields(e.NewActive),
	)
}

// gslb:service:down
type GSLBServiceDownEvent struct {
	MemberOf string
}

func (e GSLBServiceDownEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBServiceDownEvent) GetMemberOf() string {
	return e.MemberOf
}

func (e GSLBServiceDownEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, ":skull: Service Down", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.MemberOf+" is no longer active.", false, false),
			nil, nil,
		),
	)
}

// gslb:failover
type GSLBServiceFailoverEvent struct {
	MemberOf   string
	LastActive service.GSLBService
	NewActive  service.GSLBService
}

func (e GSLBServiceFailoverEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBServiceFailoverEvent) GetMemberOf() string {
	return e.MemberOf
}

func (e GSLBServiceFailoverEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, ":arrows_counterclockwise: GSLB Failover", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.MemberOf, false, false),
			nil, nil,
		),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Previous Active*", false, false),
			nil, nil,
		),
		serviceFields(e.LastActive),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*New Active*", false, false),
			nil, nil,
		),
		serviceFields(e.NewActive),
	)
}

// gslb:service:member:healthchange
type GSLBServiceMemberHealthChangeEvent struct {
	Member service.GSLBService
}

func (e GSLBServiceMemberHealthChangeEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBServiceMemberHealthChangeEvent) GetMemberOf() string {
	return e.Member.MemberOf
}

func (e GSLBServiceMemberHealthChangeEvent) SlackValue() slack.MsgOption {
	status := ":large_green_circle: Healthy"
	if !e.Member.IsHealthy {
		status = ":red_circle: Unhealthy"
	}
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, "Member Health Changed", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.Member.MemberOf+"\n*Status:* "+status, false, false),
			nil, nil,
		),
		serviceFields(e.Member),
	)
}

// gslb:service:member:add
type GSLBServiceMemberAddEvent struct {
	Service   string
	NewMember service.GSLBService
}

func (e GSLBServiceMemberAddEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBServiceMemberAddEvent) GetMemberOf() string {
	return e.Service
}

func (e GSLBServiceMemberAddEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, "Member Added to Service", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.Service, false, false),
			nil, nil,
		),
		serviceFields(e.NewMember),
	)
}

// gslb:service:member:remove
type GSLBServiceMemberRemoveEvent struct {
	Service string
	Removed service.GSLBService
}

func (e GSLBServiceMemberRemoveEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBServiceMemberRemoveEvent) GetMemberOf() string {
	return e.Service
}

func (e GSLBServiceMemberRemoveEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, "Member Removed from Service", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.Service, false, false),
			nil, nil,
		),
		serviceFields(e.Removed),
	)
}

// gslb:config:create
type GSLBConfigCreateEvent struct {
	Config service.GSLBConfig
}

func (e GSLBConfigCreateEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBConfigCreateEvent) GetMemberOf() string {
	return e.Config.MemberOf
}

func (e GSLBConfigCreateEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, ":new: GSLB Config Created", true, false)),
		configFields(e.Config),
	)
}

// gslb:config:update
type GSLBConfigUpdateEvent struct {
	LastConfig    service.GSLBConfig
	CurrentConfig service.GSLBConfig
}

func (e GSLBConfigUpdateEvent) Labels() events.Labels {
	return events.Labels{}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBConfigUpdateEvent) GetMemberOf() string {
	return e.CurrentConfig.MemberOf
}

func (e GSLBConfigUpdateEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, ":pencil2: GSLB Config Updated", true, false)),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Service:* "+e.CurrentConfig.MemberOf, false, false),
			nil, nil,
		),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*Before*", false, false),
			nil, nil,
		),
		configFields(e.LastConfig),
		slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, "*After*", false, false),
			nil, nil,
		),
		configFields(e.CurrentConfig),
	)
}

// gslb:config:delete
type GSLBConfigDeleteEvent struct {
	LastConfig service.GSLBConfig
}

func (e GSLBConfigDeleteEvent) Labels() events.Labels {
	return events.Labels{
		LabelMemberOf: {e.LastConfig.MemberOf},
	}.With(LabelMemberOf, e.GetMemberOf())
}

func (e GSLBConfigDeleteEvent) GetMemberOf() string {
	return e.LastConfig.MemberOf
}

func (e GSLBConfigDeleteEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks(
		slack.NewHeaderBlock(slack.NewTextBlockObject(slack.PlainTextType, ":wastebasket: GSLB Config Deleted", true, false)),
		configFields(e.LastConfig),
	)
}

func configFields(c service.GSLBConfig) *slack.SectionBlock {
	field := func(title, value string) *slack.TextBlockObject {
		return slack.NewTextBlockObject(slack.MarkdownType, "*"+title+":*\n"+value, false, false)
	}
	return slack.NewSectionBlock(nil, []*slack.TextBlockObject{
		field("MemberOf", c.MemberOf),
		field("FQDN", c.Fqdn),
		//field("IP", c.Ip),
		field("Port", c.Port),
		field("Datacenter", c.Datacenter),
		field("Check Type", c.CheckType),
		field("Interval", c.Interval.String()),
		field("Priority", fmt.Sprintf("%d", c.Priority)),
		field("Failure Threshold", fmt.Sprintf("%d", c.FailureThreshold)),
	}, nil)
}

func serviceFields(s service.GSLBService) *slack.SectionBlock {
	field := func(title, value string) *slack.TextBlockObject {
		return slack.NewTextBlockObject(slack.MarkdownType, "*"+title+":*\n"+value, false, false)
	}
	healthy := "No"
	if s.IsHealthy {
		healthy = "Yes"
	}
	return slack.NewSectionBlock(nil, []*slack.TextBlockObject{
		//field("FQDN", s.Fqdn),
		//field("IP", s.IP.String()),
		field("Datacenter", s.Datacenter),
		field("Healthy", healthy),
	}, nil)
}
