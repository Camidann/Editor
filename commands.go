package main

// executeCommand ejecuta un comando (q, w, wq, q!)
func (e *Editor) executeCommand() bool {
	switch e.command {
	case "q":
		return false
	case "q!":
		return false
	case "w":
		e.saveFile()
	case "wq":
		e.saveFile()
		return false
	default:
		if len(e.command) > 1 && e.command[0] == 'w' && e.command[1] == ' ' {
			e.filename = e.command[2:]
			e.saveFile()
		} else {
			e.message = "Comando no reconocido: :" + e.command
			e.mode = ModeNormal
			return true
		}
	}
	e.mode = ModeNormal
	return true
}
