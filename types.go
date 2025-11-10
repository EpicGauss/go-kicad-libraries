package main

type SymbolInput struct {
	File  string `yaml:"file"`
	Image string `yaml:"image"`

	Footprints []string `yaml:"footprints"`
	Filter     []string `yaml:"filter"`
	Env        []string `yaml:"env,omitempty"`
}

type FootprintInput struct {
	File string   `yaml:"file"`
	Env  []string `yaml:"env,omitempty"`
}

type LibraryFile struct {
	Name            string           `yaml:"name"`
	Version         string           `yaml:"version"`
	ModelsPath      string           `yaml:"outputModelsPath"`
	BaseFootprints  string           `yaml:"baseFootprints"`
	Symbols         []SymbolInput    `yaml:"symbols"`
	ExtraFootprints []FootprintInput `yaml:"extraFootprints"`
	Env             []string         `yaml:"env"`
}
