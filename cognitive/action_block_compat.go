package cognitive

import (
	actionruntime "dintal.io/harvest/aip/action"
	"dintal.io/harvest/foundry/snapshot"
)

// Compatibility aliases. Action block execution belongs to AIP.
type BlockChatClient = actionruntime.BlockChatClient
type DeterministicBlockFn = actionruntime.DeterministicBlockFn
type ActionBlockExecutor = actionruntime.ActionBlockExecutor
type BlockResult = actionruntime.BlockResult
type BlockChainResult = actionruntime.BlockChainResult

func NewActionBlockExecutor(snapshotProvider snapshot.Provider, chat BlockChatClient) *ActionBlockExecutor {
	return actionruntime.NewActionBlockExecutor(snapshotProvider, chat)
}
