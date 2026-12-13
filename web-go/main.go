package main

import (
	unixsocket "github.com/adrum/laravel-go-unix-domain-sockets"

	"app/bootstrap"
)

func main() {
	unixsocket.Run(bootstrap.Options())
}
