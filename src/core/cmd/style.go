package cmd

const (
	ansiReset = "\x1b[0m"
	ansiDim   = "\x1b[2m"
	ansiCyan  = "\x1b[36m"
	ansiGreen = "\x1b[32m"
	ansiRed   = "\x1b[31m"
	ansiBlue  = "\x1b[34m"
	ansiGray  = "\x1b[90m"
)

func color(text string, code string) string {
	return code + text + ansiReset
}

func phaseTag(phase string) string {
	switch phase {
	case "EXEC":
		return color("[EXEC]", ansiCyan)
	case "CHECK":
		return color("[CHECK]", ansiBlue)
	case "LOOP":
		return color("[LOOP]", ansiGreen)
	default:
		return color("[AGENT]", ansiGray)
	}
}
