package receiver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"time"

	"load-balancer/model"
)

const (
	synCookieMarker         = uint64(1) << 62
	synCookieTagMask        = uint64(1)<<60 - 1
	synCookieBucketDuration = 30 * time.Second
	synCookieSACK           = uint64(1)
	synCookieECN            = uint64(2)
)

// SetSYNCookieKey installs the private per-backend key before enabling cookies or receiving traffic.
func (r *Receiver) SetSYNCookieKey(key [32]byte) {
	if r.trafficStarted || r.synCookieMode != model.SYNCookiesOff {
		panic("tcp: SYN cookie key must be installed before traffic and cookie enabling")
	}
	r.synCookieKey, r.hasSYNCookieKey = key, true
}

// SetSYNCookies changes future challenges and recovery; established flows keep their state.
func (r *Receiver) SetSYNCookies(mode model.SYNCookieMode) {
	if !mode.Valid() {
		panic("tcp: invalid SYN cookie mode")
	}
	if mode == model.SYNCookiesOnOverflow && !r.hasSYNCookieKey {
		panic("tcp: SYN cookies require an explicitly installed key")
	}
	if mode == model.SYNCookiesOff && r.synCookieMode != mode {
		r.invalidateSYNCookies()
	}
	r.synCookieMode = mode
}

func (r *Receiver) GetSYNCookieStats() model.SYNCookieStats { return r.synCookieStats }

func (r *Receiver) invalidateSYNCookies() {
	r.synCookieEpoch++
}

// challengeSYNCookie returns true when the overflow attempt was handled or invalidated by a host callback.
func (r *Receiver) challengeSYNCookie(pkt model.Packet) bool {
	if r.synCookieMode != model.SYNCookiesOnOverflow || !r.hasSYNCookieKey || r.callbacks.CanOpenOverflow == nil {
		return false
	}
	epoch := r.synCookieEpoch
	allowed := r.callbacks.CanOpenOverflow()
	if r.stopped || r.connections[*pkt.Key] != nil || r.synCookieEpoch != epoch || r.synCookieMode != model.SYNCookiesOnOverflow {
		return true
	}
	if !allowed {
		return false
	}
	options := uint64(0)
	if r.sackEnabled && pkt.SACKPermitted {
		options |= synCookieSACK
	}
	if r.ecnState.Enabled && pkt.Flag&(model.FlagECE|model.FlagCWR) == model.FlagECE|model.FlagCWR {
		options |= synCookieECN
	}
	cookie := r.makeSYNCookie(*pkt.Key, pkt.Seq, r.synCookieBucket(), options)
	flags := model.FlagSYN | model.FlagACK
	if options&synCookieECN != 0 {
		flags |= model.FlagECE
	}
	r.synCookieStats.ChallengesSent++
	r.emit(model.Packet{
		Key:                pkt.Key,
		Flag:               flags,
		Seq:                cookie,
		Ack:                pkt.Seq + 1,
		ReceiveWindowBytes: r.receiveBufferBytes,
		SACKPermitted:      options&synCookieSACK != 0,
	})
	return true
}

// recoverSYNCookie directly opens an established connection without taking a SYN backlog slot.
func (r *Receiver) recoverSYNCookie(pkt model.Packet) *receiveConnection {
	if r.synCookieMode != model.SYNCookiesOnOverflow || !r.hasSYNCookieKey || !eligibleSYNCookieACK(pkt) {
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
	if r.stopped || r.connections[*pkt.Key] != nil || r.synCookieEpoch != epoch || r.synCookieMode != model.SYNCookiesOnOverflow {
		return nil
	}
	conn := &receiveConnection{
		owner:            r,
		key:              pkt.Key,
		startedAt:        r.engine.Now(),
		synTimeUnknown:   true,
		established:      true,
		state:            model.TCPEstablished,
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
	r.connections[*pkt.Key] = conn
	r.activeConnections++
	r.synCookieStats.AcceptedConnections++
	r.recordConnectionActivity(*pkt.Key, conn)
	r.notifyConnectionCounts()
	if r.stopped || r.connections[*pkt.Key] != conn {
		return nil
	}
	return conn
}

func eligibleSYNCookieACK(pkt model.Packet) bool {
	if pkt.Seq == 0 || pkt.Ack == 0 || pkt.Flag&model.FlagACK == 0 ||
		pkt.Flag&(model.FlagSYN|model.FlagRST|model.FlagURG) != 0 {
		return false
	}
	if pkt.Size == 0 {
		return pkt.Flag&model.FlagPSH == 0
	}
	return pkt.Flag&model.FlagFIN == 0
}

func (r *Receiver) synCookieBucket() uint64 {
	return uint64(r.engine.Now() / synCookieBucketDuration)
}

func (r *Receiver) validSYNCookie(key model.ClientKey, clientISN, cookie uint64) bool {
	options := cookie & 3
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
func (r *Receiver) makeSYNCookie(key model.ClientKey, clientISN, bucket, options uint64) uint64 {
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
	return synCookieMarker | tag<<2 | options
}

func writeSYNCookieString(mac hash.Hash, value string) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	mac.Write(length[:])
	mac.Write([]byte(value))
}
