// API client for MyMessenger
const API_BASE_URL = '/api';

class API {
    constructor() {
        this.token = localStorage.getItem('token');
    }

    getHeaders() {
        const headers = {
            'Content-Type': 'application/json',
        };
        
        if (this.token) {
            headers['Authorization'] = `Bearer ${this.token}`;
        }
        
        return headers;
    }

    async request(endpoint, options = {}) {
        const url = `${API_BASE_URL}${endpoint}`;
        const config = {
            ...options,
            headers: {
                ...this.getHeaders(),
                ...options.headers,
            },
        };

        try {
            const response = await fetch(url, config);
            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || `HTTP error! status: ${response.status}`);
            }

            return data;
        } catch (error) {
            console.error('API request failed:', error);
            throw error;
        }
    }

    // Auth endpoints
    async register(username, password) {
        return this.request('/register', {
            method: 'POST',
            body: JSON.stringify({ username, password }),
        });
    }

    async login(username, password) {
        const response = await this.request('/login', {
            method: 'POST',
            body: JSON.stringify({ username, password }),
        });
        
        if (response.token) {
            this.token = response.token;
            localStorage.setItem('token', response.token);
        }
        
        return response;
    }

    logout() {
        this.token = null;
        localStorage.removeItem('token');
    }

    // Chat endpoints
    async createPrivateChat(userId) {
        return this.request('/chats/private', {
            method: 'POST',
            body: JSON.stringify({ user_id: userId }),
        });
    }

    async createGroupChat(name, memberIds) {
        return this.request('/chats/group', {
            method: 'POST',
            body: JSON.stringify({ name, member_ids: memberIds }),
        });
    }

    async getUserChats() {
        return this.request('/chats');
    }

    async getChat(chatId) {
        return this.request(`/chats/${chatId}`);
    }

    async addMemberToChat(chatId, userId) {
        return this.request(`/chats/${chatId}/members`, {
            method: 'POST',
            body: JSON.stringify({ user_id: userId }),
        });
    }

    async removeMemberFromChat(chatId, userId) {
        return this.request(`/chats/${chatId}/members`, {
            method: 'DELETE',
            body: JSON.stringify({ user_id: userId }),
        });
    }

    async searchUsers(query) {
        return this.request(`/users/search?q=${encodeURIComponent(query)}`);
    }

    // Message endpoints
    async sendMessage(chatId, content) {
        return this.request(`/chats/${chatId}/messages`, {
            method: 'POST',
            body: JSON.stringify({ content }),
        });
    }

    async getChatMessages(chatId, limit = 50, offset = 0) {
        return this.request(`/chats/${chatId}/messages?limit=${limit}&offset=${offset}`);
    }

    async updateMessage(messageId, content) {
        return this.request(`/messages/${messageId}`, {
            method: 'PUT',
            body: JSON.stringify({ content }),
        });
    }

    async deleteMessage(messageId) {
        return this.request(`/messages/${messageId}`, {
            method: 'DELETE',
        });
    }
}

// Create singleton instance
const api = new API();

