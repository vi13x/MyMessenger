// Messenger application logic
let currentChatId = null;
let chats = [];
let messages = [];
let selectedMembers = [];

// Initialize messenger
document.addEventListener('DOMContentLoaded', async () => {
    await loadChats();
    setupEventListeners();
    
    // Check if we need to load a specific chat from URL
    const urlParams = new URLSearchParams(window.location.search);
    const chatId = urlParams.get('chat');
    if (chatId) {
        selectChat(parseInt(chatId));
    }
});

// Event listeners
function setupEventListeners() {
    // Logout button
    document.getElementById('logoutBtn').addEventListener('click', () => {
        logout();
    });

    // New chat button
    document.getElementById('newChatBtn').addEventListener('click', () => {
        openNewChatModal();
    });

    // Close modal
    document.getElementById('closeNewChatModal').addEventListener('click', () => {
        closeNewChatModal();
    });

    // Modal backdrop click
    document.getElementById('newChatModal').addEventListener('click', (e) => {
        if (e.target.id === 'newChatModal') {
            closeNewChatModal();
        }
    });

    // Tab switching
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const tab = btn.dataset.tab;
            switchTab(tab);
        });
    });

    // User search
    let searchTimeout;
    document.getElementById('userSearchInput').addEventListener('input', (e) => {
        clearTimeout(searchTimeout);
        const query = e.target.value.trim();
        if (query.length >= 2) {
            searchTimeout = setTimeout(() => searchUsers(query, 'private'), 300);
        } else {
            document.getElementById('userSearchResults').innerHTML = '';
        }
    });

    // Group user search
    document.getElementById('groupUserSearchInput').addEventListener('input', (e) => {
        clearTimeout(searchTimeout);
        const query = e.target.value.trim();
        if (query.length >= 2) {
            searchTimeout = setTimeout(() => searchUsers(query, 'group'), 300);
        } else {
            document.getElementById('groupUserSearchResults').innerHTML = '';
        }
    });

    // Create chat button
    document.getElementById('createChatBtn').addEventListener('click', () => {
        createChat();
    });

    // Message form
    document.getElementById('messageForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await sendMessage();
    });

    // Chat search
    document.getElementById('searchInput').addEventListener('input', (e) => {
        filterChats(e.target.value);
    });

    // Enter key in message input (but allow Shift+Enter for new line)
    document.getElementById('messageInput').addEventListener('keydown', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            document.getElementById('messageForm').dispatchEvent(new Event('submit'));
        }
    });
}

// Load chats
async function loadChats() {
    try {
        const chatsList = document.getElementById('chatsList');
        chatsList.innerHTML = '<div class="loading">Загрузка чатов...</div>';

        chats = await api.getUserChats();
        
        if (chats.length === 0) {
            chatsList.innerHTML = '<div class="loading">Нет чатов. Создайте новый!</div>';
            return;
        }

        renderChats(chats);
    } catch (error) {
        console.error('Failed to load chats:', error);
        document.getElementById('chatsList').innerHTML = 
            `<div class="error-message">Ошибка загрузки чатов: ${error.message}</div>`;
    }
}

// Render chats list
function renderChats(chatsList) {
    const container = document.getElementById('chatsList');
    
    if (chatsList.length === 0) {
        container.innerHTML = '<div class="loading">Нет чатов</div>';
        return;
    }

    container.innerHTML = chatsList.map(chat => {
        const lastMessage = chat.last_message;
        const preview = lastMessage 
            ? (lastMessage.content.length > 50 
                ? lastMessage.content.substring(0, 50) + '...' 
                : lastMessage.content)
            : 'Нет сообщений';
        
        const time = lastMessage 
            ? formatTime(new Date(lastMessage.created_at)) 
            : '';
        
        return `
            <div class="chat-item" data-chat-id="${chat.chat.id}" onclick="selectChat(${chat.chat.id})">
                <div class="chat-item-header">
                    <div class="chat-item-name">${escapeHtml(chat.chat.name)}</div>
                    <div class="chat-item-time">${time}</div>
                </div>
                <div class="chat-item-preview">${escapeHtml(preview)}</div>
            </div>
        `;
    }).join('');
}

// Filter chats
function filterChats(query) {
    const filtered = chats.filter(chat => 
        chat.chat.name.toLowerCase().includes(query.toLowerCase())
    );
    renderChats(filtered);
}

// Select chat
async function selectChat(chatId) {
    currentChatId = chatId;
    
    // Update active state in sidebar
    document.querySelectorAll('.chat-item').forEach(item => {
        item.classList.remove('active');
        if (parseInt(item.dataset.chatId) === chatId) {
            item.classList.add('active');
        }
    });

    // Show chat area
    document.getElementById('emptyState').style.display = 'none';
    document.getElementById('activeChat').style.display = 'flex';

    // Load chat info and messages
    try {
        const chatData = await api.getChat(chatId);
        updateChatHeader(chatData.chat, chatData.members);
        await loadMessages(chatId);
    } catch (error) {
        console.error('Failed to load chat:', error);
        alert('Ошибка загрузки чата: ' + error.message);
    }
}

// Update chat header
function updateChatHeader(chat, members) {
    document.getElementById('chatTitle').textContent = chat.name;
    
    const membersText = members.length > 0 
        ? `${members.length} участник${members.length > 1 ? 'ов' : ''}`
        : '';
    document.getElementById('chatMembers').textContent = membersText;
}

// Load messages
async function loadMessages(chatId) {
    try {
        const messagesList = document.getElementById('messagesList');
        messagesList.innerHTML = '<div class="loading">Загрузка сообщений...</div>';

        messages = await api.getChatMessages(chatId, 50, 0);
        
        if (messages.length === 0) {
            messagesList.innerHTML = '<div class="loading">Пока нет сообщений. Начните общение!</div>';
            return;
        }

        renderMessages(messages);
        
        // Scroll to bottom
        const container = document.querySelector('.messages-container');
        container.scrollTop = container.scrollHeight;
    } catch (error) {
        console.error('Failed to load messages:', error);
        document.getElementById('messagesList').innerHTML = 
            `<div class="error-message">Ошибка загрузки сообщений: ${error.message}</div>`;
    }
}

// Render messages
function renderMessages(messagesList) {
    const container = document.getElementById('messagesList');
    const currentUserId = getCurrentUserId(); // Would need to decode JWT or get from API

    container.innerHTML = messagesList.map(msg => {
        const isOwn = true; // TODO: Compare with current user ID from token
        const time = formatTime(new Date(msg.created_at));
        const edited = msg.edited_at ? ' (ред.)' : '';
        
        const avatarInitial = msg.username ? msg.username.charAt(0).toUpperCase() : '?';
        
        return `
            <div class="message ${isOwn ? 'own' : ''}">
                <div class="message-avatar">${avatarInitial}</div>
                <div class="message-content">
                    <div class="message-header">
                        <span class="message-author">${escapeHtml(msg.username)}</span>
                        <span class="message-time">${time}${edited}</span>
                    </div>
                    <div class="message-bubble">${escapeHtml(msg.content)}</div>
                </div>
            </div>
        `;
    }).join('');
}

// Send message
async function sendMessage() {
    if (!currentChatId) return;

    const input = document.getElementById('messageInput');
    const content = input.value.trim();

    if (!content) return;

    try {
        const message = await api.sendMessage(currentChatId, content);
        input.value = '';
        
        // Add message to list
        messages.push(message);
        renderMessages(messages);
        
        // Scroll to bottom
        const container = document.querySelector('.messages-container');
        container.scrollTop = container.scrollHeight;
        
        // Reload chats to update last message
        await loadChats();
    } catch (error) {
        console.error('Failed to send message:', error);
        alert('Ошибка отправки сообщения: ' + error.message);
    }
}

// New chat modal
function openNewChatModal() {
    document.getElementById('newChatModal').classList.add('active');
    selectedMembers = [];
    updateSelectedMembers();
}

function closeNewChatModal() {
    document.getElementById('newChatModal').classList.remove('active');
    document.getElementById('userSearchInput').value = '';
    document.getElementById('groupNameInput').value = '';
    document.getElementById('groupUserSearchInput').value = '';
    document.getElementById('userSearchResults').innerHTML = '';
    document.getElementById('groupUserSearchResults').innerHTML = '';
    selectedMembers = [];
    updateSelectedMembers();
}

function switchTab(tab) {
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.remove('active');
        if (btn.dataset.tab === tab) {
            btn.classList.add('active');
        }
    });

    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.remove('active');
    });

    if (tab === 'private') {
        document.getElementById('privateTab').classList.add('active');
    } else {
        document.getElementById('groupTab').classList.add('active');
    }
}

// Search users
async function searchUsers(query, type) {
    try {
        const users = await api.searchUsers(query);
        const container = type === 'private' 
            ? document.getElementById('userSearchResults')
            : document.getElementById('groupUserSearchResults');

        if (users.length === 0) {
            container.innerHTML = '<div class="search-result-item">Пользователи не найдены</div>';
            return;
        }

        container.innerHTML = users.map(user => {
            const isSelected = selectedMembers.some(m => m.id === user.id);
            if (isSelected && type === 'group') return '';
            
            return `
                <div class="search-result-item" data-user-id="${user.id}" onclick="selectUser(${user.id}, '${escapeHtml(user.username)}', '${type}')">
                    ${escapeHtml(user.username)}
                </div>
            `;
        }).join('');
    } catch (error) {
        console.error('Failed to search users:', error);
    }
}

// Select user
function selectUser(userId, username, type) {
    if (type === 'private') {
        createPrivateChat(userId);
        closeNewChatModal();
    } else {
        if (!selectedMembers.some(m => m.id === userId)) {
            selectedMembers.push({ id: userId, username });
            updateSelectedMembers();
            document.getElementById('groupUserSearchResults').innerHTML = '';
            document.getElementById('groupUserSearchInput').value = '';
        }
    }
}

// Update selected members display
function updateSelectedMembers() {
    const container = document.getElementById('selectedMembers');
    container.innerHTML = selectedMembers.map(member => `
        <div class="member-tag">
            ${escapeHtml(member.username)}
            <span class="member-tag-remove" onclick="removeMember(${member.id})">&times;</span>
        </div>
    `).join('');
}

// Remove member from selection
function removeMember(userId) {
    selectedMembers = selectedMembers.filter(m => m.id !== userId);
    updateSelectedMembers();
}

// Create chat
async function createChat() {
    const activeTab = document.querySelector('.tab-btn.active').dataset.tab;

    try {
        if (activeTab === 'private') {
            alert('Выберите пользователя из списка');
            return;
        } else {
            const name = document.getElementById('groupNameInput').value.trim();
            if (!name) {
                alert('Введите название группы');
                return;
            }

            if (selectedMembers.length === 0) {
                alert('Выберите хотя бы одного участника');
                return;
            }

            const memberIds = selectedMembers.map(m => m.id);
            const chat = await api.createGroupChat(name, memberIds);
            
            closeNewChatModal();
            await loadChats();
            selectChat(chat.id);
        }
    } catch (error) {
        console.error('Failed to create chat:', error);
        alert('Ошибка создания чата: ' + error.message);
    }
}

// Create private chat
async function createPrivateChat(userId) {
    try {
        const chat = await api.createPrivateChat(userId);
        closeNewChatModal();
        await loadChats();
        selectChat(chat.id);
    } catch (error) {
        console.error('Failed to create private chat:', error);
        alert('Ошибка создания чата: ' + error.message);
    }
}

// Utility functions
function formatTime(date) {
    const now = new Date();
    const diff = now - date;
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);

    if (minutes < 1) return 'только что';
    if (minutes < 60) return `${minutes} мин назад`;
    if (hours < 24) return `${hours} ч назад`;
    if (days < 7) return `${days} дн назад`;
    
    return date.toLocaleDateString('ru-RU', { 
        day: '2-digit', 
        month: '2-digit',
        year: date.getFullYear() !== now.getFullYear() ? 'numeric' : undefined
    });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function getCurrentUserId() {
    // TODO: Decode JWT token to get user ID
    // For now, return null
    return null;
}

// Make functions available globally
window.selectChat = selectChat;
window.selectUser = selectUser;
window.removeMember = removeMember;

