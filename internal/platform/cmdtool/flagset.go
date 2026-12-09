package cmdtool

import "time"

// FlagSet is an interface to pass command line flags
type FlagSet interface {
	BoolVar(p *bool, name string, value bool, usage string)
	IntVar(p *int, name string, value int, usage string)
	Float32Var(p *float32, name string, value float32, usage string)
	Float64Var(p *float64, name string, value float64, usage string)
	StringVar(p *string, name string, value string, usage string)
	StringSliceVar(p *[]string, name string, value []string, usage string)
	DateTimeVar(p *time.Time, name string, value time.Time, usage string)
	DurationVar(p *time.Duration, name string, value time.Duration, usage string)
	Var(v Value, name string, usage string)

	BoolVarP(p *bool, name, shorthand string, value bool, usage string)
	IntVarP(p *int, name, shorthand string, value int, usage string)
	Float32VarP(p *float32, name, shorthand string, value float32, usage string)
	Float64VarP(p *float64, name, shorthand string, value float64, usage string)
	StringVarP(p *string, name, shorthand string, value string, usage string)
	StringSliceVarP(p *[]string, name, shorthand string, value []string, usage string)
	DateTimeVarP(p *time.Time, name, shorthand string, value time.Time, usage string)
	DurationVarP(p *time.Duration, name, shorthand string, value time.Duration, usage string)
	VarP(v Value, name, shorthand string, usage string)
}

type Value interface {
	String() string
	Set(string) error
	Type() string
}
