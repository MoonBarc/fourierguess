/**
 * @import {createRoom} from "./game.js"
 */

async function main() {
    console.log("starting code watcher!")
    
    /**
     * @type {HTMLFormElement}
     */
    const codeForm = document.getElementById("codeForm")
    /**
     * @type {HTMLButtonElement}
     */
    const submitCode = document.getElementById("submitCode")
    /**
     * @type {HTMLFormElement}
     */
    const nameForm = document.getElementById("nameForm")
    /**
     * @type {HTMLButtonElement}
     */
    const submitName = document.getElementById("submitName")

    let code

    codeForm.onsubmit = async e => {
        e.preventDefault()
        submitCode.disabled = true
        try {
            code = new FormData(codeForm).get("code")
            const room = await getRoom(code)
            document.getElementById("roomName").innerText = room.name
            nameForm.classList.remove("hidden")
            codeForm.classList.add("hidden")
            nameForm.querySelector("input").focus()
        } catch (e) {
            console.warn(e)
            codeForm.classList.add("wrong")
            setTimeout(() => codeForm.classList.remove("wrong"), 550)
        } finally {
            submitCode.disabled = false
        }
    }

    window.bgFourier = fourierDemo(document.getElementById("backgroundCanvas"))

    nameForm.onsubmit = async e => {
        e.preventDefault()

        submitName.disabled = true
        try {
            const name = new FormData(nameForm).get("name")
            const token = await login(code, name)
            window.gameToken = token
            joinGame(code, token)
        } catch (e) {
            console.warn(e)
            nameForm.classList.add("wrong")
            setTimeout(() => nameForm.classList.remove("wrong"), 550)
        }  finally {
            submitName.disabled = false
        }
    }

    document.getElementById("createRoom").onclick = async (e) => {
        const name = prompt("enter room name")
        const nickname = prompt("enter nickname")

        await createRoom(name, nickname)
    }
}

async function login(code, name) {
    const res = await fetch(`/api/rooms/${code}/join`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({ name })
    })
    if (!res.ok) {
        throw await res.text()
    }

    return (await res.json()).token
}

async function getRoom(code) {
    console.log(`Finding room w/ code: ${code}...`)
    const res = await fetch(`/api/rooms/${code}`)
    if (!res.ok) {
        throw await res.text()
    }
    const room = await res.json()

    return room
}

document.addEventListener("DOMContentLoaded", main)

