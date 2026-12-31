document.addEventListener('DOMContentLoaded', () => {
    const dirview = document.querySelector('#dirview')
    const update = async (pathname) => {
        const searchbox = document.querySelector('nav > input#search')
        if (searchbox) searchbox.value = ''
        const response = await fetch(pathname)
        const text = await response.text()
        const dom = new DOMParser().parseFromString(text, "text/html")
        document.querySelector('nav > h1').textContent = dom.querySelector('nav > h1').textContent
        dirview.innerHTML = dom.querySelector('main > #dirview').innerHTML
        Array.from(document.querySelectorAll('#dirview > a')).forEach(v => {
            v.addEventListener('click', clickHandler)
        })
        document.title = dom.title
    }
    const clickHandler = (e) => {
        if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.target.closest('form') || !e.currentTarget || !e.currentTarget.pathname || !e.currentTarget.pathname.startsWith('/d/')) return
        e.preventDefault()
        const pathname = e.currentTarget.pathname
        update(pathname).then(() => window.history.pushState(null, null, window.location.origin + pathname)).catch(() => window.location.href = window.location.origin + pathname)
    }
    Array.from(document.querySelectorAll('#dirview > a')).forEach(v => {
        v.addEventListener('click', clickHandler)
    })
    window.addEventListener('popstate', () => update(window.location.pathname).catch(() => window.location.reload()))
})