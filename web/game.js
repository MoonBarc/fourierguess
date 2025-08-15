/**
 * @import {Fourier, Complex} from "./fourier.js"
 */

let storedRoom
let storedToken

async function joinGame(room, token, crowned = false) {
    document.getElementById("word").innerText = `code: ${room}`
    let roundInProgress = false
    storedRoom = room
    storedToken = token
    bye()

    if (crowned) {
        document.getElementById("crownMenu").classList.remove("hidden")
    }

    const startBtn = document.getElementById("startButton")
    startBtn.onclick

    /**
     * @type {CanvasRenderingContext2D}
     */
    const ctx = document.getElementById("gameCanvas").getContext("2d")
    const fourier = new Fourier(ctx)
    fourier.secondsPerRotation = 4
    fourier.scalarAnimation = true
    fourier.setupGradient = (g) => {
        g.addColorStop(0.0, "#89b4fa")
        g.addColorStop(1.0, "#89b4fa")
        return g
    }
    fourier.colors = fourier.colors.map(c => `${c}30`)
    fourier.resize() // have to do this after changing the gradient.
    fourier.showArrows = true
    fourier.paused = true


    /**
     * @type {HTMLFormElement}
     */
    const guessForm = document.getElementById("guessForm")
    const ginp = guessForm.querySelector("input")

    const points = document.getElementById("pointsEarned")
    const lb = document.getElementById("leaderboard")

    console.log("logging into game with token")
    // yeah this isn't a great idea to put a sensitive token in a URL
    // but this is a goofy little game and it's short-lived
    const ev = new EventSource(`/api/rooms/${room}/token/${token}/listen`)
    ev.onmessage = (m) => {
        const j = JSON.parse(m.data)
        console.log(j)
        switch (j.type) {
            case "word":
                document.getElementById("word").innerText = j.data
                break
            case "initialCoefficients":
                const coeffs = j.data.map(n => { return { re: n[0], im: n[1] } })
                fourier.coefficients = coeffs
                fourier.scalars = []
                fourier.paused = false
                ginp.disabled = false
                ginp.classList.remove("green")
                guessForm.reset()
                ginp.focus()
                roundInProgress = true
                startBtn.innerText = "End Round"
                startBtn.style.color = "var(--red)"
                lb.classList.add("hidden")
                break
            case "coefficients":
                const newCoeffs = j.data.map(n => { return { re: n[0], im: n[1] } })
                fourier.coefficients.push(...newCoeffs)
                break
            case "end":
                roundInProgress = false
                fourier.trace.clear()
                fourier.coefficients = []
                points.innerText = ""
                document.getElementById("word").innerText = "waiting for next..."
                startBtn.innerText = "Start"
                startBtn.style.color = "var(--green)"
                lb.classList.remove("hidden")
                break
            case "leaderboard":
                lb.innerHTML = ""
                for (const user in j.data) {
                    const elem = document.createElement("p")
                    elem.innerText = `${user}: ${j.data[user]}pts\n`
                    lb.appendChild(elem)
                }
            case "hello":
                console.log("Connected successfully!")
                break
            default:
                console.warn("unknown message found")
        }
    };
    ev.onerror = (e) => {
        console.warn(e)
    }

    startBtn.onclick = async () => {
        if (roundInProgress) {
            await end()
        } else {
            await start()
        }
    }

    guessForm.onsubmit = async e => {
        e.preventDefault()
        const guess = ginp.value

        const [correct, pointsAwarded] = await submitGuess(guess)
        if (correct) {
            ginp.disabled = true
            ginp.classList.add("green")
            points.innerText = `+ ${pointsAwarded}pts`
        } else {
            guessForm.reset()
            ginp.classList.add("wrong")
            setTimeout(() => ginp.classList.remove("wrong"), 550)
        }
    }
}

function bye() {
    document.getElementById("code").classList.add("bye")
    setTimeout(() => {
        document.getElementById("code").classList.add("hidden")
        document.getElementById("game").classList.remove("hidden")
    }, 2000)
    bgFourier.disappearing = true
}

async function start() {
    console.log("STARTING GAME!!!!!!!!!")
    const res = await fetch(`/api/rooms/${storedRoom}/token/${storedToken}/start`, { method: "POST" })
    if (res.ok) {
        console.log("done!!!!!")
    } else {
        console.warn(await res.text())
    }
}

async function end() {
    console.log("Ending round............")
    const res = await fetch(`/api/rooms/${storedRoom}/token/${storedToken}/end`, { method: "POST" })
    if (res.ok) {
        console.log("IT IS DEAD IN THE WATER")
    } else {
        console.warn(await res.text())
    }
}

async function createRoom(name, username) {
    console.log("making room...")
    const res = await fetch(`/api/rooms`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            name,
            nickname: username
        })
    })
    if (!res.ok) {
        console.warn(await res.text())
        return
    }
    const room = await res.json()
    console.log("Created room!")
    console.log(`code = ${room.code}`)

    joinGame(room.code, room.token, true)
    return room.code
}

async function submitGuess(string) {
    const res = await fetch(`/api/rooms/${storedRoom}/token/${storedToken}/guess`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            guess: string
        })
    })

    if (!res.ok) {
        console.warn(await res.text())
        return [false, 0]
    }

    console.log("guess submitted!")
    const resp = await res.json()
    return [resp.correct ?? false, resp.points]
}
