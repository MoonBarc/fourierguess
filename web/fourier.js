/**
 * @typedef {Object} Complex
 * @property {number} re
 * @property {number} im
*/

/**
 * Fourier renderer.
 * Cn values are computed on the server, this only displays them
 */
class Fourier {
    /**
     * @type {CanvasRenderingContext2D
     */
    ctx
    showArrows = true
    showCircles = false
    currentTick = 0
    lastTime
    secondsPerRotation = 20
    totalTime = 0.0
    gradient

    /**
     * @type {number}
     */
    scalars = []
    scalarAnimation = false

    /**
     * @type {Complex[]}
     */
    coefficients = []

    /**
     * @type {(CanvasGradient) => CanvasGradient}
     */
    setupGradient = (g) => {
        g.addColorStop(0.0, "#f00")
        g.addColorStop(1.0, "#00f")
        return g
    }
    disappearing = false
    paused = false
    opacity = 1.0

    colors = ["#f38ba8", "#fab387", "#f9e2af", "#a6e3a1", "#74c7ec", "#b4befe", "#cba6f7"]

    trace = new RingBuffer(500)

    /**
     * @param ctx {CanvasRenderingContext2D}
     */
    constructor(ctx) {
        this.ctx = ctx
        this.tick = this.tick.bind(this)
        requestAnimationFrame(this.tick)

        window.onresize = () => {
            this.resize()
        }
        this.resize()
    }

    resize() {
        this.ctx.canvas.width = window.innerWidth
        this.ctx.canvas.height = window.innerHeight
        const grad = this.ctx.createLinearGradient(0, 0, window.innerWidth, window.innerHeight)

        this.gradient = this.setupGradient(grad)
    }

    tick(now) {
        requestAnimationFrame(this.tick)
        if (this.paused) return;
        ++this.currentTick

        if (!this.lastTime) {
            this.lastTime = now
            return
        }

        const delta = now - this.lastTime
        this.lastTime = now

        if (delta > 100) return; // too long of a wait, jariness will ensue.

        this.totalTime += delta

        if (this.disappearing) {
            this.opacity = Math.max(this.opacity - delta / 1000 / 3, 0)
            for (let i = 0; i < this.coefficients.length; i++) {
                // scale down!
                this.coefficients[i] = cmul(this.coefficients[i], { re: 0.99, im: 0 })
            }
            if (this.opacity <= 0) this.paused = true
            this.ctx.canvas.style.opacity = this.opacity
        }

        this.clear()
        if (this.showArrows) {
            this.drawArrows()
        }
        this.drawTrace()
    }

    clear() {
        const w = this.ctx.canvas.width;
        const h = this.ctx.canvas.height;

        this.ctx.clearRect(0, 0, w, h)
    }

    drawArrows() {
        const progress = ((this.totalTime / 1000) % this.secondsPerRotation) / this.secondsPerRotation
        const c = this.ctx
        const center = {
            re: this.ctx.canvas.width / 2,
            im: this.ctx.canvas.height / 2
        }

        let lastPos = center
        for (let i = 0; i < this.coefficients.length; i++) {
            let C = 0
            if (i > 0) {
                // alternate
                C = (Math.floor((i+1) / 2)) * (i % 2 == 0 ? -1 : +1)
            }
            const coeff = this.coefficients[i]
            const circleProgress = Math.PI * 2 * C
            const base = {
                re: Math.cos(circleProgress * progress),
                im: Math.sin(circleProgress * progress)
            }
            let point = cmul(coeff, base)
            if (this.scalarAnimation) {
                if (!this.scalars[i]) {
                    this.scalars[i] = 0.0001
                } else {
                    this.scalars[i] = Math.min(this.scalars[i] + 0.005, 1.0)
                }
                point = cmul(point, { re: this.scalars[i], im: 0 })
            }

            const tpoint = cadd(point, lastPos)

            c.lineWidth = 3
            c.strokeStyle = this.colors[i % this.colors.length]
            c.beginPath()
            c.moveTo(lastPos.re, lastPos.im)
            c.lineTo(tpoint.re, tpoint.im)
            c.stroke()

            // draw circle
            if (this.showCircles) {
                c.beginPath()
                const r = cmod(point)
                c.ellipse(lastPos.re, lastPos.im, r, r, 0, 0, Math.PI * 2)
                c.stroke()
            }

            lastPos = tpoint
        }
        this.trace.add(lastPos)
    }

    drawTrace() {
        let lastPos = this.trace.get(0)
        if (!lastPos) return; // no data yet.
        const c = this.ctx
        c.beginPath()
        c.strokeStyle = this.gradient
        for (let i = 1; i < this.trace.maxSize; i++) {
            let pos = this.trace.get(i)
            if (!pos) break;
            // c.moveTo(lastPos.re, lastPos.im)
            c.lineTo(pos.re, pos.im)
            lastPos = pos
        }
        c.stroke()
    }
}

/**
 * complex multiplication
 * derived from $(a+bi)(c+di)$
 * @param {Complex} a
 * @param {Complex} b
 * @returns {Complex}
 */
function cmul(a, b) {
    return {
        re: (a.re * b.re) - (a.im * b.im),
        im: (a.re * b.im) + (a.im * b.re)
    }
}

/**
 * complex addition
 * @param {Complex} a
 * @param {Complex} b
 * @returns {Complex}
 */
function cadd(a, b) {
    return {
        re: a.re + b.re,
        im: a.im + b.im
    }
}

/**
 * returns the modulus of the complex number
 * @param {Complex} num
 * @returns {number}
 */
function cmod(num) {
    return Math.sqrt(cmodsq(num))
}

/**
 * returns the square modulus of the complex number
 * @param {Complex} num
 * @returns {number}
 */
function cmodsq(num) {
    return num.re ** 2 + num.im ** 2
}

window.fourierDemo = (canvas) => {
    const ctx = canvas.getContext("2d")
    const fourier = new Fourier(ctx)
    fourier.showArrows = true
    fourier.paused = true
    fourier.colors = fourier.colors.map(c => `${c}80`);
    // function randomCoeff() {
    //     const mod = Math.random() * 100 + 25
    //     const arg = Math.random() * 2 * Math.PI
    //     return {re: mod * Math.cos(arg), im: mod * Math.sin(arg)}
    // }
    //
    // for (let i = 0; i < 17; i++) {
    //     fourier.coefficients.push(randomCoeff())
    // }

    (async () => {
        const res = await fetch("/api/coefficients")
        const j = await res.json()
        m = j.map(m => { return { re: m[0], im: m[1] }})
        fourier.coefficients = m
        fourier.paused = false
        console.log(fourier.coefficients)
    })();

    return fourier
}

/**
 * A utility ring buffer class
 */
class RingBuffer {
    storage = []
    next = 0
    maxSize

    constructor(size) {
        this.maxSize = size
    }

    add(elem) {
        this.storage[(this.next++) % this.maxSize] = elem
    }

    /**
     * precondition: i < this.maxSize
     */
    get(i) {
        const wantsIndex = this.next - i - 1 + this.maxSize
        return this.storage[wantsIndex % this.maxSize]
    }

    clear() {
        this.storage = []
    }
}
