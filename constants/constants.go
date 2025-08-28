package constants

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

const FactoryABI = `[{"inputs":[{"internalType":"bytes32","name":"salt","type":"bytes32"}],"name":"getAddressForSalt","outputs":[{"internalType":"address","name":"","type":"address"}],"stateMutability":"view","type":"function"}]`

var (
	SmartAccountFactoryAddress                = common.HexToAddress("0x9B947df68D35281C972511B3E7BC875926f26C1A")
	EOAValidatorAddress                       = common.HexToAddress("0x74b9ae28EC45E3FA11533c7954752597C3De3e7A")
	SessionKeyValidatorAddress                = common.HexToAddress("0x34ca1501FAE231cC2ebc995CE013Dbe882d7d081")
	ContractDeployerAddress                   = common.HexToAddress("0x0000000000000000000000000000000000008006")
	AgwRegistryAddress                        = common.HexToAddress("0xd5E3efDA6bB5aB545cc2358796E96D9033496Dda")
	CanonicalDelegateRegistryAddress          = common.HexToAddress("0x0000000059A24EB229eED07Ac44229DB56C5d797")
	CanonicalExclusiveDelegateResolverAddress = common.HexToAddress("0x0000000078CC4Cc1C14E27c0fa35ED6E5E58825D")
	AgwLinkDelegationRights                   = common.HexToAddress("0xc10dcfe266c1f71ef476efbd3223555750dc271e4115626b")
	SessionKeyPolicyRegistryAddress           = common.HexToAddress("0xfD20b9d7A406e2C4f5D6Df71ABE3Ee48B2EccC9F")
	FeatureFlagRegistryAddress                = common.HexToAddress("0xb5023a9F3e948e3A4f9DBA97118EEE801fA4e265")

	BaseGasPerPubdataByte = big.NewInt(800)
	ChainID               = int64(2741)
)
