package help

func Help() {
	text := `
available commands:
	help (show help)
	workdir (shows the currently working dir)
	version (shows the actual version)
	
	`
	println(text)
}
