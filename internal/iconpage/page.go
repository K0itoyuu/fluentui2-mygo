// Package iconpage defines the Gallery's static icon batches.
package iconpage

import "strconv"

const Size = 48

func Path(style string, index int) string {
	return "icons/" + style + "-" + strconv.Itoa(index/Size) + ".json.gz"
}
