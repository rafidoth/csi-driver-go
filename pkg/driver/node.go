package driver

import (
	"context"
	"fmt"

	"github.com/container-storage-interface/spec/lib/go/csi"
)



	func (d *Driver) NodeStageVolume(context.Context, *csi.NodeStageVolumeRequest) (*csi.NodeStageVolumeResponse, error){
		fmt.Println("NodeStageVolume")
		return nil, nil
	}
	func (d *Driver) NodeUnstageVolume(context.Context, *csi.NodeUnstageVolumeRequest) (*csi.NodeUnstageVolumeResponse, error) {
		fmt.Println("NodeUnstageVolume")
		return nil, nil
	}
	func (d *Driver) NodePublishVolume(context.Context, *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
		fmt.Println("NodePublishVolume")
		return nil, nil
	}
	func (d *Driver) NodeUnpublishVolume(context.Context, *csi.NodeUnpublishVolumeRequest) (*csi.NodeUnpublishVolumeResponse, error) {
		fmt.Println("NodeUnpublishVolume")
		return nil, nil
	}
	func (d *Driver) NodeGetVolumeStats(context.Context, *csi.NodeGetVolumeStatsRequest) (*csi.NodeGetVolumeStatsResponse, error) {
		fmt.Println("NodeGetVolumeStats")
		return nil, nil
	}
	func (d *Driver) NodeExpandVolume(context.Context, *csi.NodeExpandVolumeRequest) (*csi.NodeExpandVolumeResponse, error) {
		fmt.Println("NodeExpandVolume")
		return nil, nil
	}
	func (d *Driver) NodeGetCapabilities(context.Context, *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
		fmt.Println("NodeGetCapabilities")
		return nil, nil
	}
	func (d *Driver) NodeGetInfo(context.Context, *csi.NodeGetInfoRequest) (*csi.NodeGetInfoResponse, error) {
		fmt.Println("NodeGetInfo")
		return nil, nil
	}
 