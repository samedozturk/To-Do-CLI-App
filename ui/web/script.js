async function Register(){
    const name = document.getElementById("name")
    const email = document.getElementById("email")
    // localStorage key'ini tutarlı kullanalım
    let token = localStorage.getItem("access_token")

    // Authorization header'ını doğru şekilde ekle
    const headers = { "Content-Type": "application/json" }
    if (token) headers["Authorization"] = `Bearer ${token}`

    try {
        let response = await fetch("http://localhost:8080/Register", {
            method: "POST",
            headers: headers,
            body: JSON.stringify({name: name.value, email: email.value})
        });

        if (response.ok) {
            const data = await response.text();
            console.log("Kayıt başarılı:", data);
            alert("Kayıt başarılı!");
        } else {
            console.error("Kayıt hatası:", response.status);
            alert("Kayıt başarısız!");
        }
    } catch (err) {
        console.error("Ağ hatası:", err);
        alert("Sunucuya ulaşılamıyor.");
    }
}

async function checkAndRedirect() {
    const token = localStorage.getItem("access_token");
    if (!token) return; // token yok, login sayfasında kal

    try {
        const res = await fetch("http://localhost:8080/Register", {
            method: "GET",
            headers: { "Authorization": "Bearer " + token }
        });

        if (res.ok) {
            // Token geçerli -> ana sayfaya yönlendir
            window.location.href = "/dashboard.html";
            return;
        }
    } catch (err) {
        console.error("Auth kontrol hatası:", err);
    }
}
checkAndRedirect()