package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"

	rtc "github.com/pion/webrtc/v3"
)

func main() {
	conf := rtc.Configuration{
		ICEServers: []rtc.ICEServer{
			{URLs: []string{"stun:stun.l.google.com:19302"}},
		},
	}
	peer, err := rtc.NewPeerConnection(conf)
	if err != nil {
		log.Fatalf("Failed to create PeerConnection: %v", err)
	}

	// Produce
	track, err := rtc.NewTrackLocalStaticSample(
		rtc.RTPCodecCapability{
			MimeType: rtc.MimeTypeOpus,
		}, "audio", "pion")
	if err != nil {
		log.Fatalf("Failed to create audio track: %v", err)
	}

	_, err = peer.AddTrack(track)
	if err != nil {
		log.Fatalf("Failed to add audio track: %v", err)
	}

	// Listen
	peer.OnTrack(
		func(remote *rtc.TrackRemote, receiver *rtc.RTPReceiver) {
			fmt.Println("Received remote track")
			go func() {
				for {
					packet, _, err := remote.ReadRTP()
					if err != nil {
						log.Printf("Error reading RTP packet: %v", err)
						break
					}
					// Handle playback here
					fmt.Printf("Received RTP packet: %v\n", packet)
				}
			}()
		})

	// Tear off
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt)
	<-quit // w8 for a signal

	if err := peer.Close(); err != nil {
		log.Printf("Failed to close PeerConnection: %v", err)
	}
}
