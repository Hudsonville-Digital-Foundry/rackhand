// Package faceplateports gives a device the ports its faceplate comes with.
package faceplateports

import (
	"strconv"

	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
)

func Store(r *web.Request) *web.Response {
	device, response := problems.Find(r, "device", actions.FindDevice)
	if response != nil {
		return response
	}
	added, err := actions.AddFaceplatePorts(r, device)
	if err != nil {
		return problems.Response(err)
	}
	if len(added) == 0 {
		return web.Back().With("status", device.Name+" already has its faceplate's ports.")
	}

	return web.Back().With("status", "Added "+strconv.Itoa(len(added))+" ports to "+device.Name+".")
}
