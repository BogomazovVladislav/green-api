const resultEl = document.getElementById("result");
resultEl.addEventListener("copy", e => e.preventDefault());
resultEl.addEventListener("contextmenu", e => e.preventDefault());

resultEl.addEventListener("keydown", e => {
    if (e.ctrlKey && e.key === "c") {
        e.preventDefault();
    }
});

const API_BASE_URL = (window.APP_CONFIG && window.APP_CONFIG.apiBaseUrl) || "/api/v1";

async function callApi(action) {
    const idInstance = document.getElementById("idInstance").value;
    const apiTokenInstance = document.getElementById("apiTokenInstance").value;

    let url = `${API_BASE_URL}/${action}`;
    let body = { idInstance, apiTokenInstance };

    if (action === "sendMessage") {
        body.phone = document.getElementById("phone").value;
        body.message = document.getElementById("message").value;
    }

    if (action === "sendFileByUrl") {
        const urlFile = document.getElementById("urlFile").value.trim();
        body.phone = document.getElementById("filePhone").value;
        body.urlFile = urlFile;
        body.fileName = document.getElementById("fileName").value;
    }

    try {
        const res = await fetch(url, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(body)
        });
        const data = await res.json();
        resultEl.textContent = JSON.stringify(data, null, 2);
    } catch (err) {
        resultEl.textContent = "Ошибка: " + err.message;
    }
}