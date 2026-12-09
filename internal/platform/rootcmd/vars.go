package rootcmd

// these vars are overridden using ldflags when building
var (
	Version      string
	DownloadURL  string
	AppName      string
	StorageType  string
	UpdateNotice string
)

func requireUserCredentials() bool {
	// Code temporarily retained in case authentication is needed in the future.
	return false
	// return StorageType == "Nexus"
}
