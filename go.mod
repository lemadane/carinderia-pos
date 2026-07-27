module github.com/lemadane/carinderia.pos

go 1.22.5

replace github.com/lemadane/master-router => ../masterrouter

replace github.com/lemadane/piped-template-engine-in-go => ../ptego

replace github.com/lemadane/masterkeeper => ../masterkeeper

require (
	github.com/lemadane/master-router v0.0.0-20260727070259-496cc09808e2 // indirect
	github.com/lemadane/masterkeeper v0.0.0-20260727042542-d910057a2e49 // indirect
	github.com/lemadane/piped-template-engine-in-go v0.0.0-20260726093855-97478ba96116 // indirect
)
