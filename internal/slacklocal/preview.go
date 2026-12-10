package slacklocal

// Session holds the state of one local Slack user interacting with one app.
type Session struct {
	Runtime  any              `json:"-"`
	Messages []PreviewMessage `json:"messages"`
	Modal    *PreviewView     `json:"modal,omitempty"`
	Home     *PreviewView     `json:"home,omitempty"`
}

type Interaction struct {
	Kind      string            `json:"kind"`
	Name      string            `json:"name,omitempty"`
	Text      string            `json:"text,omitempty"`
	MessageID string            `json:"messageId,omitempty"`
	Reaction  string            `json:"reaction,omitempty"`
	Component []int             `json:"component,omitempty"`
	Values    map[string]string `json:"values,omitempty"`
}

type PreviewView struct {
	Title       string             `json:"title,omitempty"`
	SubmitLabel string             `json:"submitLabel,omitempty"`
	CloseLabel  string             `json:"closeLabel,omitempty"`
	Components  []PreviewComponent `json:"components"`
}

type PreviewComponent struct {
	Kind        string             `json:"kind"`
	Name        string             `json:"name,omitempty"`
	Label       string             `json:"label,omitempty"`
	Text        string             `json:"text,omitempty"`
	Placeholder string             `json:"placeholder,omitempty"`
	Value       string             `json:"value,omitempty"`
	Required    bool               `json:"required,omitempty"`
	Options     []PreviewOption    `json:"options,omitempty"`
	Components  []PreviewComponent `json:"components,omitempty"`
}

type PreviewOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Group string `json:"group,omitempty"`
}

type PreviewMessage struct {
	ID         string             `json:"id,omitempty"`
	Text       string             `json:"text,omitempty"`
	Reactions  map[string]int     `json:"reactions,omitempty"`
	Components []PreviewComponent `json:"components,omitempty"`
}
