package gatecli

import storagepkg "github.com/gatecli/gatecli/storage"

type (
	StoredMessage = storagepkg.StoredMessage
	StoredMedia   = storagepkg.StoredMedia
	Storage       = storagepkg.Storage
)

var OpenStorage = storagepkg.Open
