package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
)

type Mode int

const (
	ModeNormal  Mode = iota // Modo normal (navegación)
	ModeInsert              // Modo inserción (escribir texto)
	ModeCommand             // Modo comando (escribir :comandos)
)

// Buffer almacena el contenido del archivo como líneas de texto
type Buffer struct {
	lines []string
}

// NewBuffer crea un buffer nuevo con una línea vacía
func NewBuffer() *Buffer {
	return &Buffer{lines: []string{""}}
}

// Editor contiene todo el estado del editor
type Editor struct {
	screen           tcell.Screen
	buffer           *Buffer
	mode             Mode
	cx, cy           int
	scrollX, scrollY int
	width, height    int
	filename         string
	command          string
	message          string
}

func NuevoEditor(filename string) (*Editor, error) {
	screen, err := tcell.NewScreen()

	//MANEJO DE ERRORES
	if err != nil {
		return nil, fmt.Errorf("creando pantalla: %w", err)
	}
	if err := screen.Init(); err != nil {
		return nil, fmt.Errorf("inicializando pantalla: %w", err)
	}

	// Cargar archivo si se proporcionó un nombre
	buffer := NewBuffer()
	if filename != "" {
		content, err := os.ReadFile(filename)
		if err == nil {
			buffer.lines = splitLines(string(content))
		}
	}

	width, height := screen.Size()

	return &Editor{
		screen:   screen,
		buffer:   buffer,
		mode:     ModeNormal,
		filename: filename,
		width:    width,
		height:   height,
		message:  `"D'Ann" - :q para salir, :w para guardar`,
	}, nil
}

// splitLines separa un string en líneas
func splitLines(s string) []string {
	if len(s) == 0 {
		return []string{""}
	}
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	lines = append(lines, s[start:])
	return lines
}

// Run inicia el bucle principal del editor
func (e *Editor) Run() error {
	defer e.screen.Fini()

	e.render()
	for {
		ev := e.screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			if !e.handleKey(ev) {
				return nil
			}
		case *tcell.EventResize:
			e.width, e.height = ev.Size()
		}
		e.render()
	}
}

// handleKey procesa teclas según el modo actual
// Retorna false para salir
func (e *Editor) handleKey(ev *tcell.EventKey) bool {
	switch e.mode {
	case ModeNormal:
		return e.handleNormalKey(ev)
	case ModeInsert:
		return e.handleInsertKey(ev)
	case ModeCommand:
		return e.handleCommandKey(ev)
	}
	return true
}

// handleNormalKey maneja teclas en modo normal
func (e *Editor) handleNormalKey(ev *tcell.EventKey) bool {
	switch ev.Key() {
	case tcell.KeyEscape:
		return true
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'h':
			e.moveCursor(0, -1)
		case 'j':
			e.moveCursor(1, 0)
		case 'k':
			e.moveCursor(-1, 0)
		case 'l':
			e.moveCursor(0, 1)
		case 'i':
			e.mode = ModeInsert
			e.message = "-- INSERT --"
		case ':':
			e.mode = ModeCommand
			e.command = ""
			e.message = ":"
		}
	}
	return true
}

// handleInsertKey maneja teclas en modo inserción
func (e *Editor) handleInsertKey(ev *tcell.EventKey) bool {
	switch ev.Key() {
	case tcell.KeyEscape:
		e.mode = ModeNormal
		e.message = ""
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		e.deleteRuneLeft()
	case tcell.KeyEnter:
		e.insertNewLine()
	case tcell.KeyRune:
		e.insertRune(ev.Rune())
	}
	return true
}

// handleCommandKey maneja teclas en modo comando
func (e *Editor) handleCommandKey(ev *tcell.EventKey) bool {
	switch ev.Key() {
	case tcell.KeyEscape:
		e.mode = ModeNormal
		e.command = ""
		e.message = ""
		return true
	case tcell.KeyEnter:
		return e.executeCommand()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(e.command) > 0 {
			e.command = e.command[:len(e.command)-1]
			e.message = ":" + e.command
		}
	case tcell.KeyRune:
		e.command += string(ev.Rune())
		e.message = ":" + e.command
	}
	return true
}

// --- Movimiento del cursor y edición ---

func (e *Editor) moveCursor(dy, dx int) {
	ny := e.cy + dy
	nx := e.cx + dx

	if ny >= 0 && ny < len(e.buffer.lines) {
		e.cy = ny
	}
	lineLen := len(e.buffer.lines[e.cy])
	if nx < 0 {
		nx = 0
	}
	if nx > lineLen {
		nx = lineLen
	}
	e.cx = nx
}

func (e *Editor) insertRune(r rune) {
	line := e.buffer.lines[e.cy]
	newLine := line[:e.cx] + string(r) + line[e.cx:]
	e.buffer.lines[e.cy] = newLine
	e.cx++
}

func (e *Editor) deleteRuneLeft() {
	if e.cx > 0 {
		line := e.buffer.lines[e.cy]
		e.buffer.lines[e.cy] = line[:e.cx-1] + line[e.cx:]
		e.cx--
	} else if e.cy > 0 {
		// Unir con línea anterior
		e.cx = len(e.buffer.lines[e.cy-1])
		e.buffer.lines[e.cy-1] += e.buffer.lines[e.cy]
		e.buffer.lines = append(e.buffer.lines[:e.cy], e.buffer.lines[e.cy+1:]...)
		e.cy--
	}
}

func (e *Editor) insertNewLine() {
	line := e.buffer.lines[e.cy]
	right := line[e.cx:]
	e.buffer.lines[e.cy] = line[:e.cx]
	// Insertar nueva línea después de la actual
	newLines := make([]string, len(e.buffer.lines)+1)
	copy(newLines, e.buffer.lines[:e.cy+1])
	newLines[e.cy+1] = right
	copy(newLines[e.cy+2:], e.buffer.lines[e.cy+1:])
	e.buffer.lines = newLines
	e.cy++
	e.cx = 0
}

// saveFile guarda el buffer al archivo
func (e *Editor) saveFile() {
	if e.filename == "" {
		e.message = "No filename (usa :w nombre.txt)"
		e.mode = ModeNormal
		return
	}
	var content string
	for i, line := range e.buffer.lines {
		if i > 0 {
			content += "\n"
		}
		content += line
	}
	if err := os.WriteFile(e.filename, []byte(content), 0644); err != nil {
		e.message = "Error guardando: " + err.Error()
	} else {
		e.message = "Guardado: " + e.filename
	}
}

// --- Renderizado ---

func (e *Editor) render() {
	e.screen.Clear()

	contentHeight := e.height - 1 // reservar la última línea para barra de estado

	// Dibujar líneas del buffer
	for y := 0; y < contentHeight; y++ {
		bufY := e.scrollY + y
		if bufY >= len(e.buffer.lines) {
			break
		}
		line := e.buffer.lines[bufY]
		// Mostrar caracteres visibles con scroll horizontal
		for x := 0; x < e.width; x++ {
			bufX := e.scrollX + x
			if bufX >= len(line) {
				break
			}
			e.screen.SetContent(x, y, rune(line[bufX]), nil, tcell.StyleDefault)
		}
	}

	// Barra de estado
	e.drawStatusBar()

	// Posicionar cursor
	// Ajustar scroll si el cursor está fuera de la pantalla
	e.adjustScroll()

	cursorX := e.cx - e.scrollX
	cursorY := e.cy - e.scrollY
	e.screen.ShowCursor(cursorX, cursorY)

	e.screen.Sync()
}

func (e *Editor) adjustScroll() {
	contentHeight := e.height - 1
	// Scroll vertical
	if e.cy < e.scrollY {
		e.scrollY = e.cy
	}
	if e.cy >= e.scrollY+contentHeight {
		e.scrollY = e.cy - contentHeight + 1
	}
	// Scroll horizontal
	if e.cx < e.scrollX {
		e.scrollX = e.cx
	}
	if e.cx >= e.scrollX+e.width {
		e.scrollX = e.cx - e.width + 1
	}
}

func (e *Editor) drawStatusBar() {
	y := e.height - 1

	// Fondo de la barra de estado
	st := tcell.StyleDefault.Background(tcell.ColorDarkCyan).Foreground(tcell.ColorWhite)

	modeStr := ""
	switch e.mode {
	case ModeNormal:
		modeStr = " NORMAL "
	case ModeInsert:
		modeStr = " INSERT "
	case ModeCommand:
		modeStr = " CMD "
	}

	fname := e.filename
	if fname == "" {
		fname = "[No Name]"
	}

	left := modeStr + " " + fname
	right := fmt.Sprintf(" %d:%d ", e.cy+1, e.cx+1)

	for x := 0; x < e.width; x++ {
		e.screen.SetContent(x, y, ' ', nil, st)
	}

	// Texto izquierdo
	for i, r := range left {
		if i >= e.width {
			break
		}
		e.screen.SetContent(i, y, r, nil, st)
	}

	// Texto derecho (alineado a la derecha)
	rightX := e.width - len(right)
	if rightX < 0 {
		rightX = 0
	}
	for i, r := range right {
		if rightX+i >= e.width {
			break
		}
		e.screen.SetContent(rightX+i, y, r, nil, st)
	}

	// Mensaje (si hay)
	if e.message != "" {
		msgX := len(left) + 1
		for i, r := range e.message {
			px := msgX + i
			if px >= e.width {
				break
			}
			e.screen.SetContent(px, y, r, nil, st)
		}
	}
}

func main() {
	filename := ""
	if len(os.Args) > 1 {
		filename = os.Args[1]
	}

	editor, err := NuevoEditor(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if err := editor.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
