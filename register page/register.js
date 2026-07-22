let name = document.getElementById("name")
console.log("hi")
let pass = document.getElementById("pass")
let btn = document.getElementById("sapbtn")
let massge = document.getElementById("mass")

btn.addEventListener("click", async function (e) {
    e.preventDefault()
    let nameValue = name.value
    let passValue = pass.value

    if (nameValue === "" || passValue === "") {
        massge.textContent = "Please enter your name and password!"
        return
    }

    try {
        let response = await fetch('http://localhost:8080/register', {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                username: nameValue,
                password: passValue
            })
        })

        let data = await response.json()

        if (response.ok) {
            massge.textContent = "register successful!"
            massge.style.color = "green"
            localStorage.setItem("token", data.token)
            localStorage.setItem("username", nameValue)
            window.location.href = "register.html"
        } else {
            massge.textContent = data.message
            massge.style.color = "red"
        }
    } catch (error) {
        console.error("Error:", error)
        massge.textContent = "An error occurred. Please try again later."
        massge.style.color = "red"
    }
})