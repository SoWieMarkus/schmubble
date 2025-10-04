package schmubble

import "os"

const usage = `
    modes:
    -solver     Run the solver service
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		panic("No arguments provided. Usage: " + usage)
	}
}
