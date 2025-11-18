// Copyright © 2023 OpenIM. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"context"

	"github.com/openimsdk/open-im-server/v3/internal/rpc/redpacket"
	"github.com/openimsdk/open-im-server/v3/pkg/common/startrpc"
	"github.com/openimsdk/open-im-server/v3/version"
	"github.com/openimsdk/tools/system/program"
	"github.com/spf13/cobra"
)

type RedPacketRpcCmd struct {
	*RootCmd
	ctx             context.Context
	configMap       map[string]any
	redPacketConfig *redpacket.Config
}

func NewRedPacketRpcCmd() *RedPacketRpcCmd {
	var redPacketConfig redpacket.Config
	ret := &RedPacketRpcCmd{redPacketConfig: &redPacketConfig}
	ret.configMap = map[string]any{
		OpenIMRPCRedPacketCfgFileName: &redPacketConfig.RpcConfig,
		RedisConfigFileName:           &redPacketConfig.RedisConfig,
		MongodbConfigFileName:         &redPacketConfig.MongodbConfig,
		ShareFileName:                 &redPacketConfig.Share,
		NotificationFileName:          &redPacketConfig.NotificationConfig,
		WebhooksConfigFileName:        &redPacketConfig.WebhooksConfig,
		LocalCacheConfigFileName:      &redPacketConfig.LocalCacheConfig,
		DiscoveryConfigFilename:       &redPacketConfig.Discovery,
	}
	ret.RootCmd = NewRootCmd(program.GetProcessName(), WithConfigMap(ret.configMap))
	ret.ctx = context.WithValue(context.Background(), "version", version.Version)
	ret.Command.RunE = func(cmd *cobra.Command, args []string) error {
		return ret.runE()
	}
	return ret
}

func (a *RedPacketRpcCmd) Exec() error {
	return a.Execute()
}

func (a *RedPacketRpcCmd) runE() error {
	return startrpc.Start(a.ctx, &a.redPacketConfig.Discovery, &a.redPacketConfig.RpcConfig.Prometheus, a.redPacketConfig.RpcConfig.RPC.ListenIP,
		a.redPacketConfig.RpcConfig.RPC.RegisterIP, a.redPacketConfig.RpcConfig.RPC.AutoSetPorts, a.redPacketConfig.RpcConfig.RPC.Ports,
		a.Index(), a.redPacketConfig.Share.RpcRegisterName.RedPacket, &a.redPacketConfig.Share, a.redPacketConfig,
		nil,
		redpacket.Start)
}
