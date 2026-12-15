package versions

import (
	"embed"
)

// FactorizedWdFab holds every shipped instrument version, keyed by version at
// the root ("4.0/scales.json", "3.15/items/..."). Consumers always address it
// version-first — config.Cat.InstrumentVersion for the server, -version for the
// simulations — so adding a version here makes it available without touching
// them.
//
//go:embed 4.0
//go:embed 3.15
var FactorizedWdFab embed.FS

//go:embed autoencoded
var AutoencodedWdFab embed.FS

//go:embed wdfab_final_spa.csv
var Spanish embed.FS