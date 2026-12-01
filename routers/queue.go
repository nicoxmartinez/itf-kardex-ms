package routers

import "itf-kardex-ms/handlers"

func SetQueue() {
	go handlers.LeerQueue("PRODUCTOS")

}
