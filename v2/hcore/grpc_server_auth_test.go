package hcore

import (
	"context"
	"net"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/hiddify/hiddify-core/v2/hello"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestCoreRPCBindFailureNeverPublishesServer(t *testing.T) {
	// Occupy the requested address so the actual bind fails.
	listener, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skipf("second loopback address unavailable: %v", err)
	}
	defer listener.Close()
	mode := SetupMode_GRPC_NORMAL_INSECURE
	t.Cleanup(func() {
		if server := grpcServer[mode]; server != nil {
			server.Stop()
			delete(grpcServer, mode)
		}
	})
	for attempt := 0; attempt < 2; attempt++ {
		_, err := StartGrpcServerByMode(listener.Addr().String(), mode, "private-key")
		if err == nil {
			t.Fatalf("attempt %d reported successful initialization despite the occupied port", attempt)
		}
		if grpcServer[mode] != nil {
			t.Fatal("failed bind published a server that would let Setup skip native initialization on retry")
		}
	}
}

func TestCoreRPCRejectsUnauthenticatedTCP(t *testing.T) {
	for _, mode := range []SetupMode{SetupMode_GRPC_NORMAL_INSECURE, SetupMode_GRPC_BACKGROUND_INSECURE} {
		if server, err := StartGrpcServerByMode("127.0.0.1:0", mode, ""); err == nil {
			server.Stop()
			t.Fatal("started TCP core control without credentials")
		}
	}
}

func TestCoreRPCPrivateSocketLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("mobile Unix transport")
	}
	path := filepath.Join(t.TempDir(), "bg.sock")
	stale, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	stale.SetUnlinkOnClose(false)
	stale.Close()
	mode := SetupMode_GRPC_BACKGROUND_INSECURE
	if _, err := StartGrpcServerByMode("unix:"+path, mode, ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { CloseGrpcServer(mode) })
	if duplicate, err := listenCore("unix", path); err == nil {
		duplicate.Close()
		t.Fatal("replaced a live socket")
	}
	conn, err := grpc.NewClient("unix://"+path, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := hello.NewHelloClient(conn).SayHello(ctx, &hello.HelloRequest{Name: "test"}); err != nil {
		t.Fatal(err)
	}
}
