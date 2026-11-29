package languageserver

// Process is the server's process number; 0 when it has none.
func (client *Client) Process() int {
	if client.command == nil || client.command.Process == nil {
		return 0
	}
	return client.command.Process.Pid
}
