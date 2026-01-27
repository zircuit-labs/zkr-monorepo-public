package p2p

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/zircuit-labs/zkr-monorepo/op-node/p2p/gating"

	ds "github.com/ipfs/go-datastore"
	"github.com/libp2p/go-libp2p"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core"
	"github.com/libp2p/go-libp2p/core/connmgr"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/metrics"
	cmgr "github.com/libp2p/go-libp2p/p2p/net/connmgr"
	"github.com/zircuit-labs/l2-geth/log"
	"github.com/zircuit-labs/l2-geth/p2p/discover"
	"github.com/zircuit-labs/l2-geth/p2p/enode"
	"github.com/zircuit-labs/l2-geth/p2p/netutil"

	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
)

var DefaultBootnodes = []string{
	// Zircuit Garfield Testnet
	"enr:-J64QP2lnCEyaksQdptErWwxc7_nehZpLNqy97C2JooN5SeAO-wrxOI-ZmdlP4ZrxIelymxYNsZWwVSpC-GepxD8gg-GAeJTmY4ogmlkgnY0gmlwhBJ28uGHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEDK1JAFhvQqHXKW5yCOW3IW1Z25XkayR6QqZdlk9E6ytKDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QGmKOSPpjYuQOO2bE8_F7Ka4f3jQUmBzKINvpVkmjw7SMwl09ei_Osfp6x9_uOaCIlkkTpyvTbfM4Vu-mmGiVoWGAeJTmY4ogmlkgnY0gmlwhAOECYyHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEDK1JAFhvQqHXKW5yCOW3IW1Z25XkayR6QqZdlk9E6ytKDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QKBdc4PhNi8WeMx2bZkTMLbSHobUzrTRoDeKFqBIx9keW2mb0l7aqeqNG2P7TC1yUs74Ncjj6ZgfdXKBE6wiw-qGAeJTmY4ogmlkgnY0gmlwhAOJTtWHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEDK1JAFhvQqHXKW5yCOW3IW1Z25XkayR6QqZdlk9E6ytKDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QL1Ok0mMTTuQPXOlaSqq8kltDr7A4-xBXZP3j1z4LQjYGF0509ydM5Hirz0mC8ZI4H_gbg76hMffPA4_0D_beUSGAeJTmY4ogmlkgnY0gmlwhAOC_DCHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEDETl6XxdS2po-cJX9a3iE45qjPdjOsMOo71DjeYJYFtqDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QEE-eetCLS813uSib05GLFkzOve7rtRRzdAv1qSXKJa8KgxTdV0Aj_mF5Pm7cJm2QwnPjctldZPuNCPqYtmOVGaGAeJTmY4ogmlkgnY0gmlwhAOHIlmHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEDETl6XxdS2po-cJX9a3iE45qjPdjOsMOo71DjeYJYFtqDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QIONR1qBZvsW00zFJx9HjY16Hch9TtfFiGs4ln0prfu2KQJRmzD5IaKzdj87Jk7aj3pla8xwq3tUvvoapEHDD-eGAeJTmY4ogmlkgnY0gmlwhBLg7_6Hb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEDETl6XxdS2po-cJX9a3iE45qjPdjOsMOo71DjeYJYFtqDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QAkDDagz8_eQOmWx7yteuTEYkixUOhpG4zl7p6LxrRvWa80kPhajktHkVgITVKcVSGq5zPSU6cbbIKCjBOIpaTmGAeJTmY4ogmlkgnY0gmlwhBCqigWHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEC9KwRG77xHn5Ky72NxbL78Pl1CyFG94L6HKusCObb4JiDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QIM8m7pI7TTJ00MJwUuWKy9e-Qq6AiklIZbXahPkL4YHeNxI0g0FlzPyoIjMHNLgZzf1bCOjc3qsPgdtAXdt5WSGAeJTmY4ogmlkgnY0gmlwhA094CSHb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEC9KwRG77xHn5Ky72NxbL78Pl1CyFG94L6HKusCObb4JiDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QIS2ek6TJeHIpswfACNvW1YBRCBB5onUo19PwZjTtKhjOpqd3be13ScqHxDBCfrzJelbtv9fAdLltbgiYqKNAAqGAeJTmY4ogmlkgnY0gmlwhBCr082Hb3BzdGFja4SC_gIAiXNlY3AyNTZrMaEC9KwRG77xHn5Ky72NxbL78Pl1CyFG94L6HKusCObb4JiDdGNwgiMrg3VkcIIjLA",
	// Zircuit Mainnet
	"enr:-J64QKTlcK8iUHy821_ICJS8hzYZWVn644LB5EnKzULSv7kMc8K2A0LbyNxrxjuESs9u-5lIsXukCQAcg4aH9WMZfOaGAeJTmY4ogmlkgnY0gmlwhA0wRTmHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEClWyawLSE1pZ8Khue43ZZX81DL-s22k3a5KXHMkj86giDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QAzG9ON7hCsIcDurEMDCTa1LXWLMSNTvVIP9Hm5OOX0-bOIS4Rp6A_UdSbBSOmWikyXs7YG4f_6uiMSqcWGlsk2GAeJTmY4ogmlkgnY0gmlwhBCqgEyHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEClWyawLSE1pZ8Khue43ZZX81DL-s22k3a5KXHMkj86giDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QAginQrOSM9qP4ZZK02B44Mkh5bjj3DPLSbqb1KT61c3XRDJvwU-9aqBFcR4Up_2AUv__VGU315buKubzy3GG--GAeJTmY4ogmlkgnY0gmlwhAOJTtWHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEClWyawLSE1pZ8Khue43ZZX81DL-s22k3a5KXHMkj86giDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QKjSEhpF-7n5jzbC2ysv6z2K-pSF3NkcFqteCwMfb27xG_IJfqPgGteHOI6mIcEgE3pqD2dq1kFnnKrIGr-TUUmGAeJTmY4ogmlkgnY0gmlwhBCqS76Hb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEDpZQu5lvtfzQYorzRHeHoMMmIxHc4uhrvw7TMxx0xn-CDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QCvN-h2oMpuiFS1y6zWdwErxKyOdCuB7832yjbvX2RmYfwQyL5ob0DdmJiPMycU50ePr4aUUCP8F5oFdWMu1UKWGAeJTmY4ogmlkgnY0gmlwhA0ztY2Hb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEDpZQu5lvtfzQYorzRHeHoMMmIxHc4uhrvw7TMxx0xn-CDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QD9JxqSBVZ7I1wE6NuCMTP0HUFKTd65Znz5FgPDP-hMWA9xweSKhy66WY4eOC_Cy13TjKq6z2SWkN4T9bwLMx-KGAeJTmY4ogmlkgnY0gmlwhBAQK6mHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEDpZQu5lvtfzQYorzRHeHoMMmIxHc4uhrvw7TMxx0xn-CDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QPBIktitpTqt9L367Ql8bQxP3klgNIvPhjILVeKUdpb8DyRhIROZIYDmU3INjRDmO7yf1RHwhi6XJX0E-SyE6-uGAeJTmY4ogmlkgnY0gmlwhBAQ9kuHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEC6aSc6Ru6e8n27JUdC5MrA3ENk4xyHw-0hkyhOdxv1vqDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QOPqZ0GGut7BgzlFr4WbiHSqPvBeWYouBg-KkfjiNX9qIKam7a8vEvD_lWdozeQEhZjtHYxyHl7k1acO3H_w4qOGAeJTmY4ogmlkgnY0gmlwhDMUMBiHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEC6aSc6Ru6e8n27JUdC5MrA3ENk4xyHw-0hkyhOdxv1vqDdGNwgiMrg3VkcIIjLA",
	"enr:-J64QNIqsxetOEICo_cyGV_2-T5eNvA_nSdwr1eE-cEx2QIOdqZmh5WMdDnwRhbhUa0NTe6lLYYY4tAq68Xt9FVdebOGAeJTmY4ogmlkgnY0gmlwhA08pKKHb3BzdGFja4SE_gIAiXNlY3AyNTZrMaEC6aSc6Ru6e8n27JUdC5MrA3ENk4xyHw-0hkyhOdxv1vqDdGNwgiMrg3VkcIIjLA",
}

type HostMetrics interface {
	gating.UnbanMetrics
	gating.ConnectionGaterMetrics
}

// SetupP2P provides a host and discovery service for usage in the rollup node.
type SetupP2P interface {
	Check() error
	Disabled() bool
	// Host creates a libp2p host service. Returns nil, nil if p2p is disabled.
	Host(log log.Logger, reporter metrics.Reporter, metrics HostMetrics) (host.Host, error)
	// Discovery creates a disc-v5 service. Returns nil, nil, nil if discovery is disabled.
	Discovery(log log.Logger, rollupCfg *rollup.Config, tcpPort uint16) (*enode.LocalNode, *discover.UDPv5, error)
	TargetPeers() uint
	BanPeers() bool
	BanThreshold() float64
	BanDuration() time.Duration
	GossipSetupConfigurables
	ReqRespSyncEnabled() bool
}

// ScoringParams defines the various types of peer scoring parameters.
type ScoringParams struct {
	PeerScoring        pubsub.PeerScoreParams
	ApplicationScoring ApplicationScoreParams
}

// Config sets up a p2p host and discv5 service from configuration.
// This implements SetupP2P.
type Config struct {
	Priv *crypto.Secp256k1PrivateKey

	DisableP2P  bool
	NoDiscovery bool

	ScoringParams *ScoringParams

	// Whether to ban peers based on their [PeerScoring] score. Should be negative.
	BanningEnabled bool
	// Minimum score before peers are disconnected and banned
	BanningThreshold float64
	BanningDuration  time.Duration

	ListenIP      net.IP
	ListenTCPPort uint16

	// Port to bind discv5 to
	ListenUDPPort uint16

	AdvertiseIP      net.IP
	AdvertiseTCPPort uint16
	AdvertiseUDPPort uint16
	Bootnodes        []*enode.Node
	DiscoveryDB      *enode.DB
	NetRestrict      *netutil.Netlist

	StaticPeers []core.Multiaddr

	HostMux             []libp2p.Option
	HostSecurity        []libp2p.Option
	NoTransportSecurity bool

	PeersLo    uint
	PeersHi    uint
	PeersGrace time.Duration

	MeshD     int // topic stable mesh target count
	MeshDLo   int // topic stable mesh low watermark
	MeshDHi   int // topic stable mesh high watermark
	MeshDLazy int // gossip target

	// FloodPublish publishes messages from ourselves to peers outside of the gossip topic mesh but supporting the same topic.
	FloodPublish bool

	// GossipTimestampThreshold is the threshold for rejecting gossip messages with payload timestamps older than this duration
	GossipTimestampThreshold time.Duration

	// If true a NAT manager will host a NAT port mapping that is updated with PMP and UPNP by libp2p/go-nat
	NAT bool

	UserAgent string

	TimeoutNegotiation time.Duration
	TimeoutAccept      time.Duration
	TimeoutDial        time.Duration

	// Underlying store that hosts connection-gater and peerstore data.
	Store ds.Batching

	EnableReqRespSync   bool
	SyncOnlyReqToStatic bool

	EnablePingService bool
}

func DefaultConnManager(conf *Config) (connmgr.ConnManager, error) {
	return cmgr.NewConnManager(
		int(conf.PeersLo),
		int(conf.PeersHi),
		cmgr.WithGracePeriod(conf.PeersGrace),
		cmgr.WithSilencePeriod(time.Minute))
}

func (conf *Config) TargetPeers() uint {
	return conf.PeersLo
}

func (conf *Config) Disabled() bool {
	return conf.DisableP2P
}

func (conf *Config) PeerScoringParams() *ScoringParams {
	if conf.ScoringParams == nil {
		return nil
	}
	return conf.ScoringParams
}

func (conf *Config) BanPeers() bool {
	return conf.BanningEnabled
}

func (conf *Config) BanThreshold() float64 {
	return conf.BanningThreshold
}

func (conf *Config) BanDuration() time.Duration {
	return conf.BanningDuration
}

func (conf *Config) ReqRespSyncEnabled() bool {
	return conf.EnableReqRespSync
}

func (conf *Config) GetGossipTimestampThreshold() time.Duration {
	return conf.GossipTimestampThreshold
}

const maxMeshParam = 1000

func (conf *Config) Check() error {
	if conf.DisableP2P {
		if len(conf.StaticPeers) > 0 {
			return errors.New("both --p2p.static and --p2p.disable are specified")
		}
		return nil
	}
	if conf.Store == nil {
		return errors.New("p2p requires a persistent or in-memory peerstore, but found none")
	}
	if !conf.NoDiscovery {
		if conf.DiscoveryDB == nil {
			return errors.New("discovery requires a persistent or in-memory discv5 db, but found none")
		}
	}
	if conf.PeersLo == 0 || conf.PeersHi == 0 || conf.PeersLo > conf.PeersHi {
		return fmt.Errorf("peers lo/hi tides are invalid: %d, %d", conf.PeersLo, conf.PeersHi)
	}
	if conf.MeshD <= 0 || conf.MeshD > maxMeshParam {
		return fmt.Errorf("mesh D param must not be 0 or exceed %d, but got %d", maxMeshParam, conf.MeshD)
	}
	if conf.MeshDLo <= 0 || conf.MeshDLo > maxMeshParam {
		return fmt.Errorf("mesh Dlo param must not be 0 or exceed %d, but got %d", maxMeshParam, conf.MeshDLo)
	}
	if conf.MeshDHi <= 0 || conf.MeshDHi > maxMeshParam {
		return fmt.Errorf("mesh Dhi param must not be 0 or exceed %d, but got %d", maxMeshParam, conf.MeshDHi)
	}
	if conf.MeshDLazy <= 0 || conf.MeshDLazy > maxMeshParam {
		return fmt.Errorf("mesh Dlazy param must not be 0 or exceed %d, but got %d", maxMeshParam, conf.MeshDLazy)
	}
	return nil
}
