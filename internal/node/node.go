// Package node orders M04 startup and shutdown: validate storage and hold its
// exclusive lock before listening, drain peer work before releasing the lock.
package node

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/fabiotomasoni/distributed_kv_db/internal/managedfs"
	"net"
	"sync"

	"github.com/fabiotomasoni/distributed_kv_db/internal/clientapi"
	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/diagnostics"
	"github.com/fabiotomasoni/distributed_kv_db/internal/raft"
	"github.com/fabiotomasoni/distributed_kv_db/internal/snapshotinstall"
	"github.com/fabiotomasoni/distributed_kv_db/internal/transport"
	"github.com/fabiotomasoni/distributed_kv_db/internal/wal"
)

type Node struct {
	peer         *transport.Peer
	client       *clientapi.Server
	clientServed chan error
	store        *wal.Store
	election     *raft.Service
	once         sync.Once
	done         chan struct{}
	served       chan error
	err          error
}

func Start(c config.Config, bootstrap bool, p transport.Processor) (*Node, error) {
	return start(c, bootstrap, p, net.Listen)
}

// StartElection adds only M05 roles, persistent votes and empty heartbeats.
// Start retains the injectable M04 processor contract for existing callers.
func StartElection(c config.Config, bootstrap bool) (*Node, error) {
	return startConfigured(c, bootstrap, nil, net.Listen, true)
}
func StartReplication(c config.Config, bootstrap bool) (*Node, error) {
	return startMode(c, bootstrap, nil, net.Listen, true, 16)
}

// StartCommitted enables M07 and rebuilds a fresh machine from the persisted
// committed prefix before binding. It exposes no client HTTP/read API.
func StartCommitted(c config.Config, bootstrap bool) (*Node, error) {
	return startRuntime(c, bootstrap, nil, net.Listen, true, 16, true)
}

// StartAPI enables PUT/DELETE and logged GET with fresh replay; v2 also enables
// atomic CAS and ordered session deduplication.
func StartAPI(c config.Config, bootstrap bool) (*Node, error) {
	return startNode(c, bootstrap, nil, net.Listen, true, 16, true, true)
}
func (n *Node) WaitApplied(ctx context.Context, r raft.LocalAppend) (raft.AppliedResult, error) {
	if n.election == nil {
		return raft.AppliedResult{}, raft.ErrUnsupported
	}
	return n.election.WaitApplied(ctx, r)
}
func (n *Node) AppendLocal(ctx context.Context, kind string, command json.RawMessage) (raft.LocalAppend, error) {
	if n.election == nil {
		return raft.LocalAppend{}, raft.ErrUnsupported
	}
	return n.election.AppendLocal(ctx, kind, command)
}
func start(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error)) (*Node, error) {
	return startConfigured(c, bootstrap, p, listen, false)
}
func startConfigured(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool) (*Node, error) {
	return startMode(c, bootstrap, p, listen, elections, 0)
}
func startMode(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int) (*Node, error) {
	return startRuntime(c, bootstrap, p, listen, elections, batch, false)
}
func startRuntime(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit bool) (*Node, error) {
	return startNode(c, bootstrap, p, listen, elections, batch, commit, false)
}

// StartAPIWithSnapshotRecovery is the explicit Phase C library entry point.
// It never bootstraps, publishes, compacts or transfers snapshots. StartAPI and
// the server CLI retain their ordinary WAL-only path by default.
func StartAPIWithSnapshotRecovery(c config.Config) (*Node, error) {
	return startNodeRecovery(c, false, nil, net.Listen, true, 16, true, true, true)
}
func startNode(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit, api bool) (*Node, error) {
	return startNodeRecovery(c, bootstrap, p, listen, elections, batch, commit, api, false)
}
func startNodeRecovery(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit, api, snapshots bool) (*Node, error) {
	return startNodeInstall(c, bootstrap, p, listen, elections, batch, commit, api, snapshots, false)
}

// StartAPIWithInstallSnapshot explicitly enables Phase F only on prepared v2
// directories. Default startup, CLI and Phase C recovery stay unchanged.
func StartAPIWithInstallSnapshot(c config.Config) (*Node, error) {
	return startNodeInstall(c, false, nil, net.Listen, true, 16, true, true, true, true)
}

// StartAPIWithInstallSnapshotTransportForTesting uses the existing Phase F
// startup and an owned listener factory for bounded transport fault tests.
// It adds no GC operation, repair, bootstrap or ordinary startup behavior.
func StartAPIWithInstallSnapshotTransportForTesting(c config.Config, listen func(string, string) (net.Listener, error)) (*Node, error) {
	if listen == nil {
		return nil, config.ErrConfig
	}
	return startNodeInstall(c, false, nil, listen, true, 16, true, true, true, true)
}
func startNodeInstall(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit, api, snapshots, install bool, live ...func(context.Context, string) error) (*Node, error) {
	return startNodeInstallObserved(c, bootstrap, p, listen, elections, batch, commit, api, snapshots, install, false, live...)
}
func startNodeInstallObserved(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit, api, snapshots, install, observe bool, live ...func(context.Context, string) error) (*Node, error) {
	return startNodeTrigger(c, bootstrap, p, listen, elections, batch, commit, api, snapshots, install, observe, nil, live...)
}
func startNodeTrigger(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit, api, snapshots, install, observe bool, trigger *raft.CompactionTriggerTesting, live ...func(context.Context, string) error) (*Node, error) {
	return startNodeManaged(c, bootstrap, p, listen, elections, batch, commit, api, snapshots, install, observe, trigger, nil, live...)
}

var managedExecutionOverride *raft.ExecutionObserver // private test seam, never CLI/config

var managedTriggerOverride *raft.CompactionTriggerTesting // assigned only by private tests, never flags/config

// StartManaged is the supported OP-M13 v2 startup, with a lifetime cluster lease.
func StartManaged(home, id, authorization string) (*Node, error) {
	permit, c, e := managedfs.Enter(home, id, authorization)
	if e != nil {
		return nil, e
	}
	n, e := startNodeManaged(c, false, nil, net.Listen, true, 16, true, true, true, true, false, managedTriggerOverride, permit)
	if e != nil {
		return nil, errors.Join(e, permit.Close())
	}
	return n, nil
}
func startNodeManaged(c config.Config, bootstrap bool, p transport.Processor, listen func(string, string) (net.Listener, error), elections bool, batch int, commit, api, snapshots, install, observe bool, trigger *raft.CompactionTriggerTesting, permission *managedfs.Permit, live ...func(context.Context, string) error) (*Node, error) {

	if !c.Valid() {
		return nil, config.ErrConfig
	}
	if c.Sessions() && (!api || !commit || !elections) {
		return nil, raft.ErrUnsupported
	}
	if snapshots && (!c.Sessions() || bootstrap || !api || !commit || !elections) {
		return nil, raft.ErrUnsupported
	}
	id := wal.Identity{ClusterID: c.ClusterID(), NodeID: c.NodeID(), ConfigHash: c.Hash()}
	var s *wal.Store
	var err error
	if permission != nil {
		s, err = wal.OpenManaged(c.DataDir(), id, permission)
	} else if bootstrap {
		if c.Sessions() {
			s, err = wal.BootstrapSessions(c.DataDir(), id)
		} else {
			s, err = wal.Bootstrap(c.DataDir(), id)
		}
	} else {
		if snapshots {
			s, err = wal.OpenSnapshotSessions(c.DataDir(), id)
		} else if c.Sessions() {
			s, err = wal.OpenSessions(c.DataDir(), id)
		} else {
			s, err = wal.Open(c.DataDir(), id)
		}
	}
	if err != nil {
		return nil, err
	}
	var election *raft.Service
	if elections {
		options := raft.Options{Managed: permission, SnapshotRecovery: snapshots, BatchSize: batch, Commit: commit, Reads: api, Sessions: c.Sessions()}
		if permission != nil {
			options.Execution = managedExecutionOverride
		}
		if install {
			options.InstallSnapshot = func(c config.Config, to, gen string, image []byte, log wal.State, next, match uint64, chunk int) (raft.SnapshotTransfer, error) {
				return snapshotinstall.NewTransfer(c, to, gen, image, log, next, match, chunk)
			}
		}
		if len(live) > 0 {
			options.LiveSwitchTestHook = live[0]
			options.LiveSwitchTestRoot = c.DataDir()
		}
		if trigger != nil {
			options.CompactionTriggerForTesting = trigger
			options.LiveSwitchTestRoot = c.DataDir()
			options.LiveSwitchTestHook = trigger.SwitchHook
		}
		if observe {
			options.GCReadinessTestRoot = c.DataDir()
		}
		election, err = raft.NewService(c, s, options)
		if err != nil {
			return nil, errors.Join(err, s.Close())
		}
		p = election.Handle
	}
	cleanupElection := func() {
		if election != nil {
			_ = election.Shutdown(context.Background())
		}
	}
	peer, err := transport.New(c, p)
	if err != nil {
		cleanupElection()
		return nil, errors.Join(err, s.Close())
	}
	l, err := listen("tcp", c.Local().Peer)
	if err != nil {
		cleanupElection()
		_ = peer.Shutdown(context.Background())
		return nil, errors.Join(err, s.Close())
	}
	if l.Addr().String() != c.Local().Peer {
		cleanupElection()
		_ = l.Close()
		_ = peer.Shutdown(context.Background())
		return nil, errors.Join(config.ErrConfig, s.Close())
	}

	var client *clientapi.Server
	var cl net.Listener
	if api {
		client, err = clientapi.New(c, election)
		if err == nil {
			cl, err = listen("tcp", c.Local().Client)
		}
		if err == nil && cl.Addr().String() != c.Local().Client {
			err = config.ErrConfig
		}
		if err != nil {
			if cl != nil {
				_ = cl.Close()
			}
			if client != nil {
				_ = client.Shutdown(context.Background())
			}
			_ = l.Close()
			cleanupElection()
			_ = peer.Shutdown(context.Background())
			return nil, errors.Join(err, s.Close())
		}
	}
	if election != nil {
		if err = election.Start(peer); err != nil {
			if cl != nil {
				_ = cl.Close()
			}
			if client != nil {
				_ = client.Shutdown(context.Background())
			}
			cleanupElection()
			_ = l.Close()
			_ = peer.Shutdown(context.Background())
			return nil, errors.Join(err, s.Close())
		}
	}
	n := &Node{client: client, clientServed: make(chan error, 1), peer: peer, store: s, election: election, done: make(chan struct{}), served: make(chan error, 1)}
	go func() { n.served <- peer.Serve(l); _ = n.Shutdown(context.Background()) }()
	if client != nil {
		go func() { n.clientServed <- client.Serve(cl); _ = n.Shutdown(context.Background()) }()
	}
	if election != nil {
		go func() { <-election.Done(); _ = n.Shutdown(context.Background()) }()
	}
	return n, nil
}
func (n *Node) Peer() *transport.Peer { return n.peer }
func (n *Node) ElectionStatus() (raft.Status, bool) {
	if n.election == nil {
		return raft.Status{}, false
	}
	return n.election.Status(), true
}

// Recovered returns detached metadata/log; it neither applies nor commits entries.
func (n *Node) Recovered() wal.State { return n.store.State() }
func (n *Node) Shutdown(ctx context.Context) error {
	n.once.Do(func() {
		go func() {
			var clientErr error
			if n.client != nil {
				clientErr = n.client.Shutdown(context.Background())
				serveClientErr := <-n.clientServed
				if errors.Is(serveClientErr, raft.ErrClosed) {
					serveClientErr = nil
				}
				clientErr = errors.Join(clientErr, serveClientErr)
			}
			var electionErr error
			if n.election != nil {
				electionErr = n.election.Shutdown(context.Background())
			}
			peerErr := n.peer.Shutdown(context.Background())
			serveErr := <-n.served
			if errors.Is(serveErr, transport.ErrClosed) {
				serveErr = nil
			}
			n.err = errors.Join(clientErr, electionErr, peerErr, serveErr, n.store.Close())
			close(n.done)
		}()
	})
	select {
	case <-n.done:
		return n.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Done closes only after listener/worker drain, storage close and LOCK release.
// It also exposes automatic fatal shutdown to the owning server process.
func (n *Node) Done() <-chan struct{} { return n.done }

func (n *Node) Diagnostics() *diagnostics.Recorder {
	if n.election == nil {
		return nil
	}
	return n.election.Diagnostics()
}

// StartAPIWithLiveSwitchForTesting restricts G to prepared private temporary v2
// directories. It adds no trigger, HTTP endpoint, bootstrap or file deletion.
func StartAPIWithLiveSwitchForTesting(c config.Config) (*Node, error) {
	return startNodeInstall(c, false, nil, net.Listen, true, 16, true, true, true, true, nil)
}
func (n *Node) SwitchGenerationForTesting(ctx context.Context) (string, error) {
	if n.election == nil {
		return "", raft.ErrUnsupported
	}
	return n.election.SwitchGenerationForTesting(ctx)
}

// StartAPIWithGCReadinessForTesting enables ONLY Phase I observation plus the
// pre-existing explicit G test capability. No GC executor is reachable here.
func StartAPIWithGCReadinessForTesting(c config.Config) (*Node, error) {
	return startNodeInstallObserved(c, false, nil, net.Listen, true, 16, true, true, true, true, true, nil)
}
func (n *Node) ObserveGCForTesting(ctx context.Context) (raft.GCReadiness, error) {
	if n.election == nil {
		return raft.GCReadiness{}, raft.ErrGCReadiness
	}
	return n.election.ObserveGCForTesting(ctx)
}

// StartAPIWithCompactionTriggerForTesting enables L.3 ONLY on prepared private
// temporary v2 G storage. No ordinary startup, HTTP/CLI, bootstrap or GC changes.
func StartAPIWithCompactionTriggerForTesting(c config.Config, opt raft.CompactionTriggerTesting) (*Node, error) {
	return startNodeTrigger(c, false, nil, net.Listen, true, 16, true, true, true, true, false, &opt)
}
func (n *Node) ObserveCompactionTriggerForTesting(ctx context.Context) (raft.CompactionTriggerViewForTesting, error) {
	if n.election == nil {
		return raft.CompactionTriggerViewForTesting{}, raft.ErrCompactionTrigger
	}
	return n.election.ObserveCompactionTriggerForTesting(ctx)
}
func (n *Node) EvaluateCompactionTriggerForTesting(ctx context.Context, inc string) (raft.CompactionTriggerViewForTesting, error) {
	if n.election == nil {
		return raft.CompactionTriggerViewForTesting{}, raft.ErrCompactionTrigger
	}
	return n.election.EvaluateCompactionTriggerForTesting(ctx, inc)
}
func (n *Node) RearmCompactionTriggerForTesting(ctx context.Context, inc string, version uint64) (raft.CompactionTriggerViewForTesting, error) {
	if n.election == nil {
		return raft.CompactionTriggerViewForTesting{}, raft.ErrCompactionTrigger
	}
	return n.election.RearmCompactionTriggerForTesting(ctx, inc, version)
}
