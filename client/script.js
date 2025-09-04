let socket;
document.getElementById('username').addEventListener('blur', () => {
    const username = document.getElementById("username").value;
    if (!socket && username) {
        socket = new WebSocket("ws://localhost:8080/ws?username=" + encodeURIComponent(username));
        socket.onmessage = function (event) {
            const li = document.createElement("li");
            li.textContent = event.data;
            document.getElementById("messages").appendChild(li);
        };
    }
});

function send() {
    const input = document.getElementById("msg");
    if (socket && socket.readyState === WebSocket.OPEN) {
        socket.send(input.value);
        input.value = '';
    }
}
