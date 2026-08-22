const API_BASE_URL = 'http://localhost:8080/api/v1';

const longUrlInput = document.getElementById('longUrl');
const customAliasInput = document.getElementById('customAlias');
const urlTitleInput = document.getElementById('urlTitle');
const urlExpiryInput = document.getElementById('urlExpiry');
const shortenBtn = document.getElementById('shortenBtn');
const resultBox = document.getElementById('resultBox');
const shortUrlDisplay = document.getElementById('shortUrlDisplay');
const copyBtn = document.getElementById('copyBtn');

const userNameEl = document.getElementById('userName');
const logoutBtn = document.getElementById('logoutBtn');

document.addEventListener('DOMContentLoaded', () => {
    loadUser();
});

shortenBtn.addEventListener('click', handleShorten);
copyBtn.addEventListener('click', handleCopy);
logoutBtn.addEventListener('click', handleLogout);

function loadUser() {
    const user = localStorage.getItem('user');
    const token = localStorage.getItem('token');

    if (!token || !user) {
        window.location.href = 'pages/login.html';
        return;
    }

    const userData = JSON.parse(user);
    userNameEl.textContent = userData.name || userData.email;
}

async function handleShorten() {
    const token = localStorage.getItem('token');
    if (!token) {
        window.location.href = 'pages/login.html';
        return;
    }

    const longUrl = longUrlInput.value.trim();
    if (!longUrl) {
        showToast('Please enter a URL', 'error');
        return;
    }

    const payload = {
        url: longUrl,
        title: urlTitleInput.value.trim() || undefined,
        expires_at: urlExpiryInput.value ? new Date(urlExpiryInput.value).toISOString() : undefined
    };

    const alias = customAliasInput.value.trim();
    if (alias) {
        payload.custom_alias = alias;
    }

    try {
        const response = await fetch(`${API_BASE_URL}/short-code/urls`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${token}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(payload)
        });

        if (!response.ok) {
            const err = await response.json().catch(() => ({}));
            throw new Error(err.message || 'Failed to shorten URL');
        }

        const result = await response.json();
        const shortCode = result.shortCode || result.short_code || result.code;

        const fullShortUrl = `http://localhost:8080/${shortCode}`;
        shortUrlDisplay.href = fullShortUrl;
        shortUrlDisplay.textContent = fullShortUrl;

        resultBox.style.display = 'block';

    } catch (error) {
        showToast(error.message, 'error');
    }
}

function handleCopy() {
    const url = shortUrlDisplay.textContent;
    navigator.clipboard.writeText(url).then(() => {
        showToast('Copied!', 'success');
    });
}

window.copyUrl = function(shortCode) {
    const url = `http://localhost:8080/${shortCode}`;
    navigator.clipboard.writeText(url).then(() => {
        showToast('Copied!', 'success');
    });
};

function handleLogout() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    window.location.href = 'pages/login.html';
}

function truncateUrl(url, maxLength) {
    if (!url) return '';
    if (url.length <= maxLength) return url;
    return url.substring(0, maxLength) + '...';
}

function formatDate(dateString) {
    if (!dateString) return '';
    const date = new Date(dateString);
    return date.toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric',
        year: 'numeric'
    });
}

function showToast(message, type = 'success') {
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.textContent = message;
    document.body.appendChild(toast);

    setTimeout(() => {
        toast.remove();
    }, 3000);
}