const joinForm = document.querySelector("#join-form");
const messageForm = document.querySelector("#message-form");
const usernameInput = document.querySelector("#username");
const roomInput = document.querySelector("#room");
const messageInput = document.querySelector("#message-input");
const messagesEl = document.querySelector("#messages");
const roomTitle = document.querySelector("#room-title");
const userPill = document.querySelector("#user-pill");
const statusDot = document.querySelector("#status-dot");
const statusText = document.querySelector("#status-text");

let socket;
let currentUser = "guest";
let currentRoom = "general";

function connect() {
  if (socket) {
    socket.close();
  }

  currentUser = clean(usernameInput.value, "guest");
  currentRoom = clean(roomInput.value, "general");
  usernameInput.value = currentUser;
  roomInput.value = currentRoom;
  roomTitle.textContent = currentRoom;
  userPill.textContent = currentUser;
  messagesEl.replaceChildren();
  setStatus(false, "Đang kết nối...");

  const protocol = location.protocol === "https:" ? "wss" : "ws";
  const url = `${protocol}://${location.host}/ws?room=${encodeURIComponent(currentRoom)}&username=${encodeURIComponent(currentUser)}`;
  socket = new WebSocket(url);

  socket.addEventListener("open", () => setStatus(true, "Đã kết nối"));
  socket.addEventListener("close", () => setStatus(false, "Mất kết nối"));
  socket.addEventListener("error", () => setStatus(false, "Lỗi kết nối"));
  socket.addEventListener("message", (event) => {
    const message = JSON.parse(event.data);
    appendMessage(message);
  });
}

function appendMessage(message) {
  const item = document.createElement("article");
  item.className = "message";
  if (message.username === currentUser) {
    item.classList.add("mine");
  }

  const meta = document.createElement("div");
  meta.className = "message-meta";

  const author = document.createElement("span");
  author.textContent = message.username;

  const time = document.createElement("span");
  time.textContent = new Intl.DateTimeFormat("vi-VN", {
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(message.created_at));

  const content = document.createElement("div");
  content.className = "message-content";
  content.textContent = message.content;

  meta.append(author, time);
  item.append(meta, content);
  messagesEl.append(item);
  messagesEl.scrollTop = messagesEl.scrollHeight;
}

function setStatus(connected, text) {
  statusDot.classList.toggle("connected", connected);
  statusText.textContent = text;
}

function clean(value, fallback) {
  const trimmed = value.trim();
  return trimmed || fallback;
}

joinForm.addEventListener("submit", (event) => {
  event.preventDefault();
  connect();
});

messageForm.addEventListener("submit", (event) => {
  event.preventDefault();
  const content = messageInput.value.trim();
  if (!content || !socket || socket.readyState !== WebSocket.OPEN) {
    return;
  }

  socket.send(JSON.stringify({ content }));
  messageInput.value = "";
  messageInput.focus();
});

connect();

