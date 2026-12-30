window.addEventListener('load', () => {
    document.body.style.overflowY = 'scroll'
    const input = document.createElement('input')
    input.id = 'search'
    input.type = 'text'
    input.placeholder = "Search..."
    input.oninput = () => {
        const key = normalizer.searchKey(input.value)
        document.querySelectorAll('.searchable > a').forEach((v)=>{
            v.classList.toggle('hidden', !normalizer.searched(v.getAttribute('key'), key))
        })
    }
    document.querySelector('nav').appendChild(input)
})