package cobra

import (
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
)

type FlagSet struct {
	*pflag.FlagSet
}

func WrapFlagSet(f *pflag.FlagSet) *FlagSet {
	return &FlagSet{f}
}

func (f *FlagSet) DateTimeVar(p *time.Time, name string, value time.Time, usage string) {
	f.DateTimeVarP(p, name, "", value, usage)
}

func (f *FlagSet) Var(v cmdtool.Value, name, usage string) {
	f.VarP(v, name, "", usage)
}

func (f *FlagSet) DateTimeVarP(p *time.Time, name, shorthand string, value time.Time, usage string) {
	f.VarP(newDateTimeValue(p, value), name, shorthand, usage)
}

func (f *FlagSet) VarP(v cmdtool.Value, name, shorthand, usage string) {
	flag := f.VarPF(v, name, shorthand, usage)
	if bv, ok := v.(goBoolFlag); ok && bv.IsBoolFlag() {
		flag.NoOptDefVal = "true"
	}
}

type dateTimeValue struct {
	*time.Time
}

func newDateTimeValue(p *time.Time, value time.Time) *dateTimeValue {
	*p = value
	return &dateTimeValue{p}
}

func (d *dateTimeValue) Set(s string) (err error) {
	*d.Time, err = time.Parse(time.RFC3339, strings.TrimSpace(s))
	return err
}

func (d *dateTimeValue) Type() string {
	return "time"
}

func (d *dateTimeValue) String() string { return d.Format(time.RFC3339) }

type goBoolFlag interface {
	cmdtool.Value
	IsBoolFlag() bool
}
