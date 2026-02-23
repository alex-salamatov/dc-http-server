package main

import (
	"fmt"

	"github.com/alex-salamatov/http_upload_download/pkg/upldownl"
)

func main() {
	fmt.Println("Server for file download")

	upldownl.RunDownloadHttpSrv()
}
