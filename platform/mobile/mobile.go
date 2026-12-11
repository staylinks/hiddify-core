package mobile

import (
	"context"
	"fmt"
	_ "net/http/pprof"
	"path/filepath"

	"github.com/hiddify/hiddify-core/v2/hcommon"
	hcore "github.com/hiddify/hiddify-core/v2/hcore"
	_ "github.com/sagernet/gomobile"
	"github.com/sagernet/sing-box/experimental/libbox"
	"google.golang.org/protobuf/proto"
)

type SetupOptions struct {
	BasePath        string
	WorkingDir      string
	TempDir         string
	Debug           bool
	Mode            int
	FixAndroidStack bool
}

func SetupPrivate(opt *SetupOptions, platformInterface libbox.PlatformInterface) error {
	// Both endpoints live inside the app sandbox (the shared app group on iOS).
	if opt == nil || !filepath.IsAbs(opt.BasePath) {
		return fmt.Errorf("missing private core base directory")
	}
	var socket string
	switch hcore.SetupMode(opt.Mode) {
	case hcore.SetupMode_GRPC_NORMAL_INSECURE:
		socket = "fg.sock"
	case hcore.SetupMode_GRPC_BACKGROUND_INSECURE:
		socket = "bg.sock"
	default:
		return fmt.Errorf("unsupported mobile core mode")
	}
	return hcore.Setup(&hcore.SetupRequest{
		BasePath:          opt.BasePath,
		WorkingDir:        opt.WorkingDir,
		TempDir:           opt.TempDir,
		FlutterStatusPort: 0,
		Listen:            "unix:" + filepath.Join(opt.BasePath, socket),
		Debug:             opt.Debug,
		Mode:              hcore.SetupMode(opt.Mode),
		FixAndroidStack:   opt.FixAndroidStack,
	}, platformInterface)
}

// func Start(configPath string, configContent string, platformInterface libbox.PlatformInterface) (*hcore.CoreInfoResponse, error) {
// 	state, err := hcore.StartWithPlatformInterface(&hcore.StartRequest{
// 		ConfigContent: configContent,
// 		ConfigPath:    configPath,
// 	}, platformInterface)
// 	return state, err
// }

func Start(configPath string, configContent string) error {
	_, err := hcore.StartService(libbox.BaseContext(nil), &hcore.StartRequest{
		ConfigPath:    configPath,
		ConfigContent: configContent,
	})
	return err
}

// SystemInfo returns the notification statistics in the service process.
func SystemInfo() ([]byte, error) {
	info, err := (&hcore.CoreService{}).GetSystemInfo(context.Background(), &hcommon.Empty{})
	if err != nil {
		return nil, err
	}
	return proto.Marshal(info)
}

func Stop() error {
	_, err := hcore.Stop()
	return err
}

func GetServerPublicKey() []byte {
	return hcore.GetGrpcServerPublicKey()
}

func AddGrpcClientPublicKey(clientPublicKey []byte) error {
	return hcore.AddGrpcClientPublicKey(clientPublicKey)
}

func Close(mode int) {
	hcore.Close(hcore.SetupMode(mode))
}

func Test() string {
	return "Hello from mobile"
}

func Pause() {
	hcore.Pause()
}

func Wake() {
	hcore.Wake()
}
