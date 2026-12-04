// Copyright (C) 2022-2025, Lux Industries Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package precompiles

import (
	"lux.network/crypto/common"
	"lux.network/evm/precompile/contracts/nativeminter"
	"lux.network/evm/precompile/contracts/warp"
)

var (
	NativeMinterPrecompile = common.BytesToAddress(nativeminter.ContractAddress.Bytes())
	WarpPrecompile         = common.BytesToAddress(warp.ContractAddress.Bytes())
)
