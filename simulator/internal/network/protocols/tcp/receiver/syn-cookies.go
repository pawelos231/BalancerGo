package receiver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"hash"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"
)

const (
	synCookieMarker         = uint64(1) << 62
	synCookieTagMask        = uint64(1)<<60 - 1
	synCookieBucketDuration = 30 * time.Second
	synCookieSACK           = uint64(1)
	synCookieECN            = uint64(2)
	synCookieWindowScaling  = uint64(4)
	synCookieScaledFormat   = uint64(1) << 63
	synCookieScaleShift     = 3
	synCookieScaledTagShift = 7
	synCookieScaledTagMask  = uint64(1)<<55 - 1
	synCookieScaledOptions  = uint64(1)<<synCookieScaledTagShift - 1
)

// SetSYNCookieKey installs the private per-backend key before enabling cookies or receiving traffic.
func (r *Receiver) SetSYNCookieKey(key [32]byte) {
	if r.trafficStarted || r.synCookieMode != tcp.SYNCookiesOff {
		panic("tcp: SYN cookie key must be installed before traffic and cookie enabling")
	}
	r.synCookieKey, r.hasSYNCookieKey = key, true
}

// SetSYNCookies changes future challenges and recovery; established flows keep their state.
func (r *Receiver) SetSYNCookies(mode tcp.SYNCookieMode) {
	if !mode.Valid() {
		panic("tcp: invalid SYN cookie mode")
	}
	if mode == tcp.SYNCookiesOnOverflow && !r.hasSYNCookieKey {
		panic("tcp: SYN cookies require an explicitly installed key")
	}
	if mode == tcp.SYNCookiesOff && r.synCookieMode != mode {
		r.invalidateSYNCookies()
	}
	r.synCookieMode = mode
}

func (r *Receiver) GetSYNCookieStats() tcp.SYNCookieStats { return r.synCookieStats }

func (r *Receiver) invalidateSYNCookies() {
	r.synCookieEpoch++
}

// challengeSYNCookie returns true when the overflow attempt was handled or invalidated by a host callback.
func (r *Receiver) challengeSYNCookie(pkt packetmodel.Packet) bool {
	if r.synCookieMode != tcp.SYNCookiesOnOverflow || !r.hasSYNCookieKey || r.callbacks.CanOpenOverflow == nil {
		return false
	}
	epoch := r.synCookieEpoch
	allowed := r.callbacks.CanOpenOverflow()
	if r.stopped || r.connectionForKey(pkt.Key) != nil || r.synCookieEpoch != epoch || r.synCookieMode != tcp.SYNCookiesOnOverflow {
		return true
	}
	if !allowed {
		return false
	}
	options := uint64(0)
	if r.sackEnabled && pkt.SACKPermitted {
		options |= synCookieSACK
	}
	if r.ecnState.Enabled && pkt.Flag&(packetmodel.FlagECE|packetmodel.FlagCWR) == packetmodel.FlagECE|packetmodel.FlagCWR {
		options |= synCookieECN
	}
	if r.windowScaling && pkt.WindowScalePermitted {
		options |= synCookieWindowScaling | uint64(min(pkt.WindowScale, tcp.MaxWindowScale))<<synCookieScaleShift
	}
	cookie := r.makeSYNCookie(*pkt.Key, pkt.Seq, r.synCookieBucket(), options)
	flags := packetmodel.FlagSYN | packetmodel.FlagACK
	if options&synCookieECN != 0 {
		flags |= packetmodel.FlagECE
	}
	r.synCookieStats.ChallengesSent++
	r.emit(packetmodel.Packet{
		Key:                  pkt.Key,
		Flag:                 flags,
		Seq:                  cookie,
		Ack:                  pkt.Seq + 1,
		ReceiveWindowBytes:   tcp.EncodeReceiveWindow(uint64(r.receiveBufferBytes), 0),
		SACKPermitted:        options&synCookieSACK != 0,
		WindowScalePermitted: options&synCookieWindowScaling != 0,
		WindowScale:          tcp.ReceiveWindowScale(r.receiveBufferBytes),
	})
	return true
}

// recoverSYNCookie directly opens an established connection without taking a SYN backlog slot.
func (r *Receiver) recoverSYNCookie(pkt packetmodel.Packet) *receiveConnection {
	if r.synCookieMode != tcp.SYNCookiesOnOverflow || !r.hasSYNCookieKey || !eligibleSYNCookieACK(pkt) {
		return nil
	}
	cookie := pkt.Ack - 1
	if cookie&synCookieMarker == 0 {
		return nil
	}
	if !r.validSYNCookie(*pkt.Key, pkt.Seq-1, cookie) {
		r.synCookieStats.ValidationDroppedPackets++
		return nil
	}
	epoch := r.synCookieEpoch
	if r.callbacks.CanEstablish != nil && !r.callbacks.CanEstablish() {
		return nil
	}
	if r.stopped || r.connectionForKey(pkt.Key) != nil || r.synCookieEpoch != epoch || r.synCookieMode != tcp.SYNCookiesOnOverflow {
		return nil
	}
	conn := &receiveConnection{
		owner:            r,
		key:              pkt.Key,
		startedAt:        r.engine.Now(),
		synTimeUnknown:   true,
		established:      true,
		state:            tcp.TCPEstablished,
		peerInitialSeq:   pkt.Seq - 1,
		serverInitialSeq: cookie,
		sendNextSeq:      cookie + 1,
		sackPermitted:    cookie&synCookieSACK != 0,
		ecnNegotiated:    cookie&synCookieECN != 0,
		receiver: receiveBuffer{
			nextExpectedSeq: pkt.Seq,
			capacity:        r.receiveBufferBytes,
		},
	}
	conn.windowScaled = cookie&synCookieScaledFormat != 0
	if conn.windowScaled {
		conn.localWindowScale = tcp.ReceiveWindowScale(r.receiveBufferBytes)
		conn.peerWindowScale = uint8((cookie & synCookieScaledOptions) >> synCookieScaleShift)
	} else {
		conn.receiver.capacity = min(conn.receiver.capacity, tcp.DefaultReceiveBufferBytes)
	}
	r.registerConnection(conn)
	r.activeConnections++
	r.synCookieStats.AcceptedConnections++
	r.recordConnectionActivity(conn)
	r.notifyConnectionCounts()
	if r.stopped || !r.isCurrentConnection(conn) {
		return nil
	}
	return conn
}

func eligibleSYNCookieACK(pkt packetmodel.Packet) bool {
	if pkt.Seq == 0 || pkt.Ack == 0 || pkt.Flag&packetmodel.FlagACK == 0 ||
		pkt.Flag&(packetmodel.FlagSYN|packetmodel.FlagRST|packetmodel.FlagURG) != 0 {
		return false
	}
	if pkt.Size == 0 {
		return pkt.Flag&packetmodel.FlagPSH == 0
	}
	return pkt.Flag&packetmodel.FlagFIN == 0
}

func (r *Receiver) synCookieBucket() uint64 {
	return uint64(r.engine.Now() / synCookieBucketDuration)
}

func (r *Receiver) validSYNCookie(key packetmodel.ClientKey, clientISN, cookie uint64) bool {
	options := cookie & 3
	if cookie&synCookieScaledFormat != 0 {
		options = cookie & synCookieScaledOptions
	}
	bucket := r.synCookieBucket()
	for index := 0; index < 2; index++ {
		expected := r.makeSYNCookie(key, clientISN, bucket, options)
		var candidateBytes, expectedBytes [8]byte
		binary.BigEndian.PutUint64(candidateBytes[:], cookie)
		binary.BigEndian.PutUint64(expectedBytes[:], expected)
		if hmac.Equal(candidateBytes[:], expectedBytes[:]) {
			return true
		}
		if bucket == 0 {
			break
		}
		bucket--
	}
	return false
}

// Each variable-length tuple component has its own length prefix; options and reset epoch are authenticated.
func (r *Receiver) makeSYNCookie(key packetmodel.ClientKey, clientISN, bucket, options uint64) uint64 {
	mac := hmac.New(sha256.New, r.synCookieKey[:])
	writeSYNCookieString(mac, key.SrcIP.String())
	writeSYNCookieString(mac, key.DstIP.String())
	writeSYNCookieString(mac, key.Protocol.String())
	var fields [29]byte
	binary.BigEndian.PutUint16(fields[0:2], key.SrcPort)
	binary.BigEndian.PutUint16(fields[2:4], key.DstPort)
	binary.BigEndian.PutUint64(fields[4:12], clientISN)
	binary.BigEndian.PutUint64(fields[12:20], bucket)
	binary.BigEndian.PutUint64(fields[20:28], r.synCookieEpoch)
	fields[28] = byte(options)
	mac.Write(fields[:])
	tag := binary.BigEndian.Uint64(mac.Sum(nil)[:8]) & synCookieTagMask
	if options&synCookieWindowScaling != 0 {
		// Seven authenticated option bits retain both peers' agreement without
		// server-side SYN state. Legacy cookies keep their original 60-bit tag.
		tag &= synCookieScaledTagMask
		return synCookieMarker | synCookieScaledFormat | tag<<synCookieScaledTagShift | options
	}
	return synCookieMarker | tag<<2 | options
}

func writeSYNCookieString(mac hash.Hash, value string) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	mac.Write(length[:])
	mac.Write([]byte(value))
}
