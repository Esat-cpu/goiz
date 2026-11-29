import { PlayerList } from "./player-list.js";
import { bindQuizControls } from "./quiz-controls.js";

window.quizRoom = Object.freeze({
  players: new PlayerList(document.querySelector(".players-card"), document.body.dataset.playerId),
});

const isAdmin = document.body.dataset.screen === "admin";
const path = isAdmin ? "/admin/ws" : "/ws";
const protocol = location.protocol === "https:" ? "wss:" : "ws:";
const ws = new WebSocket(`${protocol}//${location.host}${path}`);
const updateStartButton = isAdmin ? bindQuizControls(ws, window.quizRoom.players) : null;

ws.onopen = () => {
  updateStartButton?.();
  console.log("Connected");
};
ws.onclose = e => {
  if (isAdmin) window.quizRoom.players.setUnavailable();
  updateStartButton?.();
  console.log("Closed:", e.code);
};
ws.onerror = e => console.log("Error:", e);
ws.onmessage = (event) => {
  let message;
  try {
    message = JSON.parse(event.data);
  } catch {
    return;
  }
  if (message?.type !== "lobby_players" || !Array.isArray(message.players)) return;

  const players = message.players.map(player => ({
    id: player?.ID,
    nickname: player?.Nickname,
    online: true,
  }));
  window.quizRoom.players.replace(players);
  updateStartButton?.();
};
