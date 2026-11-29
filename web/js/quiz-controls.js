export function bindQuizControls(socket, playerList) {
  const select = document.querySelector("#quiz-select");
  const placeholder = select.options[0];
  const button = document.querySelector("#start-button");
  const status = document.querySelector("#game-status");

  function canStart() {
    return select.selectedIndex > 0 && socket.readyState === WebSocket.OPEN && playerList.players.size > 0;
  }

  function updateStartButton() {
    button.disabled = !canStart();
  }

  async function loadQuizzes() {
    try {
      const response = await fetch("/admin/quizzes");
      if (!response.ok) throw new Error("Quiz catalog request failed");
      const quizzes = await response.json();
      for (const quiz of quizzes) {
        if (!Number.isSafeInteger(quiz?.id) || typeof quiz.title !== "string" || !quiz.title.trim()) continue;
        select.add(new Option(quiz.title, String(quiz.id)));
      }
      select.disabled = select.options.length === 1;
      placeholder.textContent = select.disabled ? "Kayıtlı yarışma yok" : "Yarışma seç";
    } catch {
      placeholder.textContent = "Yarışmalar yüklenemedi";
    }
    updateStartButton();
  }

  select.addEventListener("change", updateStartButton);
  button.addEventListener("click", () => {
    if (!canStart()) return;
    socket.send(JSON.stringify({ type: "start_game", quiz_id: Number(select.value) }));
    status.textContent = "Başlatma isteği gönderildi.";
  });
  loadQuizzes();
  return updateStartButton;
}
