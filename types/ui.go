package types

type SelectOption struct {
	Label       string
	Value       string
	Description string
}

type SelectMenu struct {
	CustomId    string
	Placeholder string
	Options     []SelectOption
	MaxValues   int
}

type Field struct {
	Title       string
	Description string
	Inline      bool
}

type Embed struct {
	Title       string
	Description string
	Author      string
	Footer      string
	Fields      []Field
}

type ButtonStyle int

const (
	ButtonPrimary ButtonStyle = iota
	ButtonSecondary
	ButtonDanger
)

type Button struct {
	Label    string
	CustomID string
	Style    ButtonStyle
	Disabled bool
}

type Message struct {
	Content string
	Selects []SelectMenu
	Embeds  []Embed
	Buttons []Button
}

type OutbundMessage struct {
	Platform       UserPlatform
	Message        Message
	DM             bool
	ChannelId      string
	UpdateKey      string
	FinalizeUpdate bool
}
