// Authentication utilities
function checkAuth() {
    const token = localStorage.getItem('token');
    if (!token) {
        // Redirect to login if no token
        if (window.location.pathname !== '/' && window.location.pathname !== '/register') {
            window.location.href = '/';
        }
        return false;
    }
    return true;
}

function logout() {
    localStorage.removeItem('token');
    api.logout();
    window.location.href = '/';
}

// Check auth on page load
if (window.location.pathname.includes('chat')) {
    if (!checkAuth()) {
        window.location.href = '/';
    }
}

