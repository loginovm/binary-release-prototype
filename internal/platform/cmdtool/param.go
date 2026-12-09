package cmdtool

type ParamT interface {
	int | bool | string | []string
}

// Param represents a CLI flag or parameter with its value and metadata.
// It provides methods to safely work with parameter values including:
// - Getting the value (Get)
// - Checking if value was set (Empty)
// - Binding to flag sets (Bind)
//
// Example:
//
//	p := NewParam("name", "description", "default")
//	p.Bind(flagSet)
//	if !p.Empty() {
//	    value := p.Get()
//	}
//
// The zero value is not valid, use NewParam to create instances.
type Param[T ParamT] struct {
	Name        string
	Description string
	Shorthand   string
	Default     T
	Value       *T
}

func NewParam[T ParamT](name, description string, defaultValue T) *Param[T] {
	return NewParamWithShorthand(name, description, "", defaultValue)
}

func NewParamWithShorthand[T ParamT](name, description, shorthand string, defaultValue T) *Param[T] {
	return &Param[T]{
		Name:        name,
		Description: description,
		Shorthand:   shorthand,
		Default:     defaultValue,
		Value:       new(T),
	}
}

func (p *Param[T]) Bind(set FlagSet) {
	switch p := any(p).(type) {
	case *Param[int]:
		set.IntVarP(p.Value, p.Name, p.Shorthand, p.Default, p.Description)
	case *Param[bool]:
		set.BoolVarP(p.Value, p.Name, p.Shorthand, p.Default, p.Description)
	case *Param[string]:
		set.StringVarP(p.Value, p.Name, p.Shorthand, p.Default, p.Description)
	case *Param[[]string]:
		set.StringSliceVarP(p.Value, p.Name, p.Shorthand, p.Default, p.Description)
	}
}

func (p *Param[T]) Get() T {
	if p.Value != nil {
		return *p.Value
	}
	return p.Default
}

func (p *Param[T]) Empty() bool {
	switch v := any(p.Get()).(type) {
	case int:
		return v == 0
	case bool:
		return !v
	case string:
		return v == ""
	case []string:
		return len(v) == 0
	default:
		return true
	}
}
