package client

import (
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Existing callers use the client API; protocol state stays inside its TCP sender.
func (c *Client) SetRecoveryMode(mode tcp.RecoveryMode)   { c.transport.SetRecoveryMode(mode) }
func (c *Client) EstablishConnection()                    { c.transport.EstablishConnection() }
func (c *Client) HandlePacket(packet packetmodel.Packet)  { c.transport.HandlePacket(packet) }
func (c *Client) SetSender(send func(packetmodel.Packet)) { c.transport.SetSender(send) }

func (c *Client) SetReceiveBufferBytes(bytes int)       { c.transport.SetReceiveBufferBytes(bytes) }
func (c *Client) SetWindowScalingEnabled(enabled bool)  { c.transport.SetWindowScalingEnabled(enabled) }
func (c *Client) SetMSSBytes(bytes int)                 { c.transport.SetMSSBytes(bytes) }
func (c *Client) SetSACKEnabled(enabled bool)           { c.transport.SetSACKEnabled(enabled) }
func (c *Client) SetECNEnabled(enabled bool)            { c.transport.SetECNEnabled(enabled) }
func (c *Client) SetRTOConfig(config tcp.RTOConfig)     { c.transport.SetRTOConfig(config) }
func (c *Client) SetCloseConfig(config tcp.CloseConfig) { c.transport.SetCloseConfig(config) }
func (c *Client) SetIdleTimeout(timeout time.Duration)  { c.transport.SetIdleTimeout(timeout) }

func (c *Client) SetCongestionConfig(config tcp.CongestionConfig) {
	c.transport.SetCongestionConfig(config)
}

func (c *Client) SetCongestionConfigWithMSS(config tcp.CongestionConfig, mssBytes int) {
	c.transport.SetCongestionConfigWithMSS(config, mssBytes)
}

func (c *Client) Key() packetmodel.ClientKey { return c.transport.Key() }

// KeyRef returns the client's shared, immutable connection key. Do not modify it.
func (c *Client) KeyRef() *packetmodel.ClientKey { return c.transport.KeyRef() }

func (c *Client) IsHandshakeCompleted() bool          { return c.transport.IsHandshakeCompleted() }
func (c *Client) IsTerminated() bool                  { return c.transport.IsTerminated() }
func (c *Client) IsClosing() bool                     { return c.transport.IsClosing() }
func (c *Client) StreamCompleted() bool               { return c.transport.StreamCompleted() }
func (c *Client) GetState() tcp.ClientState           { return c.transport.GetState() }
func (c *Client) GetConnectionState() tcp.CloseState  { return c.transport.GetConnectionState() }
func (c *Client) GetTransferState() tcp.TransferState { return c.transport.GetTransferState() }
func (c *Client) GetRTOState() tcp.RTOState           { return c.transport.GetRTOState() }
func (c *Client) GetECNState() tcp.ECNState           { return c.transport.GetECNState() }

func (c *Client) GetCongestionState() tcp.CongestionState {
	return c.transport.GetCongestionState()
}
