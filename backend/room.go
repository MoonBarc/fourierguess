package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"math"
	"math/big"
	"math/cmplx"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

var fourierMaxCoefficients = 500
var fourierInitialCoefficients = 1

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type User struct {
	id        string
	events    chan *Event
	connected atomic.Bool
	Name      string `json:"name"`
	Points    int    `json:"points"`
	Crown     bool   `json:"crown"`
}

type Round struct {
	word           Word
	correctGuesses map[*User]struct{}
	end            chan struct{}
	coefficients   atomic.Uint32
}

type Room struct {
	Id          string           `json:"id"`
	Name        string           `json:"name"`
	Members     map[string]*User `json:"members"`
	membersLock sync.RWMutex
	broadcast   chan Event
	round       *Round
}

func (r *Room) broadcastEvents() {
	for e := range r.broadcast {
		func() {
			r.membersLock.RLock()
			defer r.membersLock.RUnlock()
			for _, m := range r.Members {
				if m.connected.Load() {
					m.events <- &e
				}
			}
		}()
	}

	// room closing, propagate close to individual user channels
	r.membersLock.RLock()
	defer r.membersLock.RUnlock()
	for _, m := range r.Members {
		close(m.events)
	}
}

func (r *Room) broadcastLeaderboard() {
	userPointMap := map[string]int{}
	r.membersLock.RLock()
	defer r.membersLock.RUnlock()
	for u := range maps.Values(r.Members) {
		userPointMap[u.Name] = u.Points
	}
	r.broadcast <- Event{
		Type: "leaderboard",
		Data: userPointMap,
	}
}

func (r *Room) runRound() {
	r.round = &Round{
		word:         getRandomWord(),
		coefficients: atomic.Uint32{},
		end:          make(chan struct{}, 1),
	}
	defer func() {
		// clean up when done
		r.round = nil
	}()

	// sanitization of word
	w := strings.Builder{}
	for _, ch := range r.round.word.word {
		if unicode.IsLetter(ch) {
			w.WriteRune('_')
		} else {
			w.WriteRune(ch)
		}
	}

	r.broadcast <- Event{
		Type: "word",
		Data: w.String(),
	}

	firstCoeffs := computeAllCoefficients(r.round.word.function, fourierInitialCoefficients)

	r.broadcast <- Event{
		Type: "initialCoefficients",
		Data: encodableCoefficients(firstCoeffs),
	}

	currentCoeff := fourierInitialCoefficients*2 + 1
	r.round.coefficients.Add(uint32(currentCoeff))

	for {
		end := false
		select {
		case <-r.round.end:
			log.Println("round ended")
			end = true
		case <-time.NewTimer(1 * time.Second).C:
		}
		if end {
			break
		}

		coeffs := make([]complex128, 0)
		foundOne := false
		for currentCoeff <= fourierMaxCoefficients {
			sign := 1
			if currentCoeff%2 == 0 {
				sign = -1
			}
			C := (1 + currentCoeff) / 2 * sign
			currentCoeff += 1
			coeff := computeCoeff(r.round.word.function, C)
			coeffs = append(coeffs, coeff)
			if cmplx.Abs(coeff) >= threshold {
				// this is big enough
				foundOne = true
				log.Printf("C=%v", C)
				break
			}
		}

		if !foundOne {
			// it would not be good to send 270 zeroes for no reason
			break
		}

		r.broadcast <- Event{
			Type: "coefficients",
			Data: encodableCoefficients(coeffs),
		}
		r.round.coefficients.Add(uint32(len(coeffs)))
	}
	log.Println("done revealing")

	r.broadcastLeaderboard()
	r.broadcast <- Event{
		Type: "end",
		Data: nil,
	}
}

var rooms map[string]*Room = map[string]*Room{}

func roomGetId(w http.ResponseWriter, r *http.Request) {
	id := getIdString(w, r, "id")
	if id == nil {
		return
	}

	room, ok := rooms[*id]
	if !ok {
		errResp(w, http.StatusNotFound, "room not found")
		return
	}

	jsonResp(w, map[string]any{
		"name": room.Name,
	})
}

func genIdString(length int) string {
	alphabet := []string{"a", "b", "c", "d", "e", "f", "z", "GUH"}
	code := ""
	for _ = range length {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic(err)
		}
		code += alphabet[n.Int64()]
	}
	return code
}

type RoomCreateRequest struct {
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
}

func makeUser(name string, crown bool) *User {
	return &User{
		id:     genIdString(169),
		events: make(chan *Event, 5),
		Name:   name,
		Points: 0,
		Crown:  crown,
	}
}

func roomCreate(w http.ResponseWriter, r *http.Request) {
	req := getJSONBody[RoomCreateRequest](w, r)
	if req == nil {
		return
	}

	if len(req.Name) < 2 {
		errResp(w, http.StatusBadRequest, "room name too short")
		return
	}

	if len(req.Nickname) < 1 {
		errResp(w, http.StatusBadRequest, "nickname too short")
		return
	}

	code := genIdString(5)
	room := &Room{
		Name:      req.Name,
		Id:        code,
		Members:   map[string]*User{},
		broadcast: make(chan Event, 10),
	}
	user := makeUser(req.Nickname, true)
	room.Members[user.id] = user

	rooms[code] = room

	go room.broadcastEvents()

	jsonResp(w, map[string]any{
		"code":  room.Id,
		"token": user.id,
	})
}

type RoomJoinRequest struct {
	Name string `json:"name"`
}

func roomJoinId(w http.ResponseWriter, r *http.Request) {
	id := getIdString(w, r, "id")
	if id == nil {
		return
	}

	req := getJSONBody[RoomJoinRequest](w, r)
	if req == nil {
		return
	}

	if len(req.Name) < 1 {
		errResp(w, http.StatusBadRequest, "name too short")
		return
	}

	// does room exist
	room, ok := rooms[*id]
	if !ok {
		errResp(w, http.StatusNotFound, "room not found!")
		return
	}

	room.membersLock.Lock()
	defer room.membersLock.Unlock()

	for m := range maps.Values(room.Members) {
		if m.Name == req.Name {
			errResp(w, http.StatusConflict, "name already in use")
			return
		}
	}

	user := makeUser(req.Name, false)

	room.Members[user.id] = user

	jsonResp(w, map[string]any{
		"token": user.id,
	})
}

func roomListen(w http.ResponseWriter, r *http.Request) {
	rid := getIdString(w, r, "id")
	if rid == nil {
		return
	}
	token := getIdString(w, r, "token")
	if token == nil {
		return
	}

	// verify this is real
	room, ok := rooms[*rid]
	if !ok {
		errResp(w, http.StatusNotFound, "room not found")
		return
	}

	room.membersLock.RLock()
	user, ok := room.Members[*token]
	if !ok {
		errResp(w, http.StatusUnauthorized, "invalid token")
		room.membersLock.RUnlock()
		return
	}
	user.connected.Store(true)
	room.membersLock.RUnlock()

	defer func() {
		room.membersLock.RLock()
		defer room.membersLock.RUnlock()
		room.Members[*token].connected.Store(false)
	}()

	// listen to events
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		internalServerError(w, fmt.Errorf("the event toilet is NOT flushable"))
		return
	}

	user.events <- &Event{
		Type: "hello",
		Data: nil,
	}

	for {
		end := false
		select {
		case ev, ok := <-user.events:
			if !ok {
				end = true
			}
			packet, err := json.Marshal(ev)
			if err != nil {
				internalServerError(w, err)
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", packet)
			flusher.Flush()
		case <-r.Context().Done():
			end = true
		}
		if end {
			break
		}
	}
}

func roomStart(w http.ResponseWriter, r *http.Request) {
	rid := getIdString(w, r, "id")
	if rid == nil {
		return
	}
	token := getIdString(w, r, "token")
	if token == nil {
		return
	}

	room, ok := rooms[*rid]
	if !ok {
		errResp(w, http.StatusNotFound, "room not found")
		return
	}
	room.membersLock.RLock()
	user, ok := room.Members[*token]
	if !ok {
		errResp(w, http.StatusUnauthorized, "invalid token")
		return
	}

	if !user.Crown {
		errResp(w, http.StatusForbidden, "not crowned")
		return
	}
	room.membersLock.RUnlock()

	if room.round != nil {
		errResp(w, http.StatusConflict, "round already in progress!")
		return
	}

	go room.runRound()

	okResp(w)
}

func roomEnd(w http.ResponseWriter, r *http.Request) {
	rid := getIdString(w, r, "id")
	if rid == nil {
		return
	}
	token := getIdString(w, r, "token")
	if token == nil {
		return
	}

	room, ok := rooms[*rid]
	if !ok {
		errResp(w, http.StatusNotFound, "room not found")
		return
	}
	room.membersLock.RLock()
	user, ok := room.Members[*token]
	if !ok {
		errResp(w, http.StatusUnauthorized, "invalid token")
		return
	}

	if !user.Crown {
		errResp(w, http.StatusForbidden, "not crowned")
		return
	}
	room.membersLock.RUnlock()

	if room.round == nil {
		errResp(w, http.StatusConflict, "no round in progress")
		return
	}

	room.round.end <- struct{}{}

	okResp(w)
}

type GuessRequest struct {
	Guess string `json:"guess"`
}

func roomGuess(w http.ResponseWriter, r *http.Request) {
	req := getJSONBody[GuessRequest](w, r)
	if req == nil {
		return
	}

	rid := getIdString(w, r, "id")
	if rid == nil {
		return
	}
	token := getIdString(w, r, "token")
	if token == nil {
		return
	}

	room, ok := rooms[*rid]
	if !ok {
		errResp(w, http.StatusNotFound, "room not found")
		return
	}
	room.membersLock.RLock()
	user, ok := room.Members[*token]
	if !ok {
		errResp(w, http.StatusUnauthorized, "invalid token")
		return
	}

	room.membersLock.RUnlock()

	if room.round == nil {
		errResp(w, http.StatusConflict, "no round in progress")
		return
	}

	correct := strings.ToLower(req.Guess) == strings.ToLower(room.round.word.word)
	pointsAwarded := 0

	if correct {
		pointsAwarded = awardPointsCalc(room.round.coefficients.Load())
		user.Points += pointsAwarded
	}

	jsonResp(w, map[string]any{
		"correct": correct,
		"points":  pointsAwarded,
	})
}

func awardPointsCalc(numCoeffsSent uint32) int {
	return int(500 * math.Pow(math.E, float64(numCoeffsSent)/-50))
}
