package main

import (
	laravel "go.laravel.com"

	"rackhand/bootstrap"
)

func main() {
	bootstrap.HostedAppKey()
	laravel.Run(bootstrap.Options())
}
