let accessToken = null;
let currentGameId = null;
let selectedCards = [];
let ws = null;

// API call helper
async function apiCall(endpoint, data) {
    const response = await fetch(endpoint, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(data)
    });
    return await response.json();
}

// Show message
function showMessage(elementId, message, isError = false) {
    const element = document.getElementById(elementId);
    element.textContent = message;
    element.className = 'message ' + (isError ? 'error' : 'success');
}

// Hide message
function hideMessage(elementId) {
    const element = document.getElementById(elementId);
    element.style.display = 'none';
}

// Register user
async function register() {
    const nickname = document.getElementById('nickname').value;
    const password = document.getElementById('password').value;

    if (!nickname || !password) {
        showMessage('auth-message', 'Введите nickname и password', true);
        return;
    }

    const result = await apiCall('/user/register', { nickname, password });

    if (result.success) {
        accessToken = result.accessToken;
        document.getElementById('user-nickname').textContent = result.nickname;
        showMessage('auth-message', 'Регистрация успешна!');

        setTimeout(() => {
            document.getElementById('auth-section').style.display = 'none';
            document.getElementById('room-section').style.display = 'block';
            listRooms();
        }, 1000);
    } else {
        showMessage('auth-message', result.exception.message, true);
    }
}

// Create room
async function createRoom() {
    const result = await apiCall('/set/room/create', { accessToken });

    if (result.success) {
        currentGameId = result.gameId;
        showMessage('room-message', 'Комната создана!');
        setTimeout(() => {
            enterGame();
        }, 500);
    } else {
        showMessage('room-message', result.exception.message, true);
    }
}

// List rooms
async function listRooms() {
    const result = await apiCall('/set/room/list', { accessToken });

    if (result.success) {
        const roomsList = document.getElementById('rooms-list');
        roomsList.innerHTML = '<h3>Доступные комнаты:</h3>';

        if (result.games && result.games.length > 0) {
            result.games.forEach(game => {
                const roomDiv = document.createElement('div');
                roomDiv.className = 'room-item';
                roomDiv.innerHTML = `
                    <span>Комната ${game.id}</span>
                    <button onclick="joinRoom(${game.id})">Войти</button>
                `;
                roomsList.appendChild(roomDiv);
            });
        } else {
            roomsList.innerHTML += '<p>Нет доступных комнат. Создайте новую!</p>';
        }
    }
}

// Join room
async function joinRoom(gameId) {
    const result = await apiCall('/set/room/enter', { accessToken, gameId });

    if (result.success) {
        currentGameId = result.gameId;
        showMessage('room-message', 'Вы вошли в комнату!');
        setTimeout(() => {
            enterGame();
        }, 500);
    } else {
        showMessage('room-message', result.exception.message, true);
    }
}

// Enter game
function enterGame() {
    document.getElementById('room-section').style.display = 'none';
    document.getElementById('game-section').style.display = 'block';
    document.getElementById('game-id').textContent = currentGameId;
    refreshField();
}

// Refresh field
async function refreshField() {
    const result = await apiCall('/set/field', { accessToken });

    if (result.success) {
        document.getElementById('user-score').textContent = result.score;
        document.getElementById('game-status').textContent = result.status;
        renderField(result.cards);

        if (result.status === 'ended') {
            showMessage('game-message', 'Игра завершена! Нет больше доступных сетов.');
            setTimeout(() => showScores(), 1000);
        }
    } else {
        showMessage('game-message', result.exception.message, true);
    }
}

// Render field
function renderField(cards) {
    const field = document.getElementById('field');
    field.innerHTML = '';

    cards.forEach(card => {
        const cardDiv = document.createElement('div');
        cardDiv.className = 'card';
        cardDiv.dataset.cardId = card.id;
        cardDiv.onclick = () => toggleCardSelection(card.id);

        const shapesDiv = document.createElement('div');
        shapesDiv.className = 'card-shapes';

        for (let i = 0; i < card.count; i++) {
            const shape = document.createElement('div');
            shape.className = `shape color-${card.color} fill-${card.fill} shape-${card.shape}`;
            shapesDiv.appendChild(shape);
        }

        cardDiv.appendChild(shapesDiv);
        field.appendChild(cardDiv);
    });
}

// Toggle card selection
function toggleCardSelection(cardId) {
    const cardDiv = document.querySelector(`[data-card-id="${cardId}"]`);

    if (selectedCards.includes(cardId)) {
        selectedCards = selectedCards.filter(id => id !== cardId);
        cardDiv.classList.remove('selected');
    } else {
        if (selectedCards.length < 3) {
            selectedCards.push(cardId);
            cardDiv.classList.add('selected');
        }
    }

    if (selectedCards.length === 3) {
        pickSet();
    }
}

// Pick set
async function pickSet() {
    const result = await apiCall('/set/pick', {
        accessToken,
        cards: selectedCards
    });

    if (result.success) {
        if (result.isSet) {
            showMessage('game-message', `Правильно! +1 очко. Ваш счёт: ${result.score}`);
        } else {
            showMessage('game-message', `Неправильно! -1 очко. Ваш счёт: ${result.score}`, true);
        }

        selectedCards = [];
        setTimeout(() => {
            hideMessage('game-message');
            refreshField();
        }, 1500);
    } else {
        showMessage('game-message', result.exception.message, true);
        clearSelection();
    }
}

// Clear selection
function clearSelection() {
    selectedCards = [];
    document.querySelectorAll('.card').forEach(card => {
        card.classList.remove('selected');
    });
}

// Add cards
async function addCards() {
    const result = await apiCall('/set/add', { accessToken });

    if (result.success) {
        showMessage('game-message', 'Карты добавлены на поле!');
        setTimeout(() => {
            hideMessage('game-message');
            refreshField();
        }, 1000);
    } else {
        showMessage('game-message', result.exception.message, true);
    }
}

// Show scores
async function showScores() {
    const result = await apiCall('/set/scores', { accessToken });

    if (result.success) {
        const scoresList = document.getElementById('scores-list');
        scoresList.innerHTML = '';

        result.users.sort((a, b) => b.score - a.score);

        result.users.forEach((user, index) => {
            const scoreDiv = document.createElement('div');
            scoreDiv.className = 'score-item';
            scoreDiv.innerHTML = `
                <span>${index + 1}. ${user.name}</span>
                <span><strong>${user.score} очков</strong></span>
            `;
            scoresList.appendChild(scoreDiv);
        });

        document.getElementById('scores-modal').style.display = 'block';
    }
}

// Close scores
function closeScores() {
    document.getElementById('scores-modal').style.display = 'none';
}

// Close modal on outside click
window.onclick = function(event) {
    const modal = document.getElementById('scores-modal');
    if (event.target === modal) {
        modal.style.display = 'none';
    }
}