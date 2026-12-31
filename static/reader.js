window.addEventListener('load', () => {
    const {location, document} = window
    if (location.pathname.endsWith('/')) window.history.replaceState('', null, window.location.origin + window.location.pathname.slice(0, -1) + window.location.search + window.location.hash)
    document.querySelectorAll('img').forEach(img => {
        img.draggable = false
    })
    const keyList = [
        'ArrowLeft', 'ArrowRight'
    ]
    const prev = () => {
        if (document.querySelector('nav#i-r-nav a#i-r-prev')) document.querySelector('nav#i-r-nav a#i-r-prev').click()
    }
    const next = () => {
        if (document.querySelector('nav#i-r-nav a#i-r-next')) document.querySelector('nav#i-r-nav a#i-r-next').click()
    }
    document.onkeydown = function(e) {
        if (!keyList.includes(e.key) || e.ctrlKey) return
        e.preventDefault()
        if (e.key == 'ArrowLeft') prev()
        if (e.key == 'ArrowRight') next()
    }
    let posX = 0, posY = 0, relX = 0, relY = 0, time
    document.onpointerdown = function (e) {
        if (e.pointerType != 'touch' || e.button) return
        posX = e.clientX
        posY = e.clientY
        time = Date.now()
        document.onpointermove = (e) => {
            relX = posX - e.clientX
            relY = posY - e.clientY
        }
        document.onpointerup = document.onpointercancel = document.onpointerout = document.onpointerleave = (e) => {
            if (Math.abs(relX) + Math.abs(relY) >= 16) {
                if (relX*relY == 0 && Math.abs(relX) || relX*relY != 0 && Math.abs(relX/relY) >= 2) {
                    if (relX > 0) next()
                    if (relX < 0) prev()
                }
            }
            document.onpointermove = document.onpointerup = document.onpointercancel = document.onpointerout = document.onpointerleave = null
        }
    }
})