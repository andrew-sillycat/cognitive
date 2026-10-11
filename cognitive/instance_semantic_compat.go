package cognitive

import (
	"dintal.io/harvest/aip/km"
	kmclient "dintal.io/harvest/aip/kmclient"
)

type InstanceSemanticRW = km.InstanceSemanticRW
type InstanceSemanticUploader = km.InstanceSemanticUploader
type SyncResult = km.SyncResult

func NewInstanceSemanticUploader(client kmclient.KMClient, store InstanceSemanticRW) *km.InstanceSemanticUploader {
	return km.NewInstanceSemanticUploader(client, store)
}
