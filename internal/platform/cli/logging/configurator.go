package logging

import "go.uber.org/zap"

type FlagSet interface {
	BoolVar(p *bool, name string, value bool, usage string)
}

type Configurator struct {
	cfg Config
}

func (c *Configurator) Create() *zap.Logger {
	return GetLogger(&c.cfg)
}

func NewLoggerConfiguratorFromFlags(flags FlagSet) *Configurator {
	configurator := &Configurator{}

	flags.BoolVar(&configurator.cfg.Verbose, "verbose", false, "verbose mode")
	flags.BoolVar(&configurator.cfg.Silent, "silent", false, "silent mode")
	flags.BoolVar(&configurator.cfg.NoColor, "no-color", false, "disable color output")

	return configurator
}
