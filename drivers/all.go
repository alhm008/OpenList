package drivers

import (
	_ "github.com/OpenListTeam/OpenList/v4/drivers/115"
	_ "github.com/OpenListTeam/OpenList/v4/drivers/115_open"
	_ "github.com/OpenListTeam/OpenList/v4/drivers/alias"
	_ "github.com/OpenListTeam/OpenList/v4/drivers/crypt"
	_ "github.com/OpenListTeam/OpenList/v4/drivers/local"
	_ "github.com/OpenListTeam/OpenList/v4/drivers/virtual"
)

// All do nothing, just for import
// same as _ import
func All() {
}
