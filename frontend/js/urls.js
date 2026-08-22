const API_BASE_URL = 'http://localhost:8080/api/v1';

const urlsTable = document.getElementById('urlsTable');
const searchInput = document.getElementById('searchInput');
const sortBy = document.getElementById('sortBy');
const refreshBtn = document.getElementById('refreshBtn');
const pagination = document.getElementById('pagination');
const userNameEl = document.getElementById('userName');
const logoutBtn = document.getElementById('logoutBtn');

// Stats elements
const totalUrlsEl = document.getElementById('totalUrls');
const totalClicksEl = document.getElementById('totalClicks');
const todayClicksEl = document.getElementById('todayClicks');
const topUrlEl = document.getElementById('topUrl');

let allUrls = [];
let filteredUrls = [];

document.addEventListener('DOMContentLoaded', () => {
    loadUser();
    loadUrls();
});

searchInput.addEventListener('input', handleSearch);
sortBy.addEventListener('change', handleSort);
refreshBtn.addEventListener('click', loadUrls);
logoutBtn.addEventListener('click', handleLogout);

function loadUser() {
    const user = localStorage.getItem('user');
    const token = localStorage.getItem('token');

    if (!token || !user) {
        window.location.href = '/pages/login.html';
        return;
    }

    const userData = JSON.parse(user);
    userNameEl.textContent = userData.name || userData.email;
}

async function loadUrls() {
    const token = localStorage.getItem('token');
    if (!token) {
        window.location.href = '/pages/login.html';
        return;
    }

    try {
        console.log('Loading URLs with token:', token.slice(0, 20) + '...');

        const response = await fetch(`${API_BASE_URL}/short-code/urls`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        console.log('URLs response status:', response.status);

        if (!response.ok) {
            const errorText = await response.text();
            console.error('URLs error response:', errorText);
            throw new Error('Failed to load URLs (' + response.status + ')');
        }

        const data = await response.json();
        console.log('Raw URLs response data:', data);

        let urlsArray = [];
        if (Array.isArray(data)) {
            urlsArray = data;
        } else if (data && Array.isArray(data.urls)) {
            urlsArray = data.urls;
        } else if (data && Array.isArray(data.data)) {
            urlsArray = data.data;
        }

        console.log('Normalized URLs array:', urlsArray);

        allUrls = urlsArray;
        filteredUrls = [...allUrls];

        applySort();
        renderTable();
        await renderStats();

        // No pagination anymore
        if (pagination) pagination.innerHTML = '';

    } catch (error) {
        console.error('Error loading URLs:', error);
        showToast('Failed to load URLs', 'error');
    }
}

function handleSearch() {
    const query = searchInput.value.toLowerCase().trim();
    
    if (query) {
        filteredUrls = allUrls.filter(url => 
            (url.original_url && url.original_url.toLowerCase().includes(query)) ||
            (url.short_code && url.short_code.toLowerCase().includes(query)) ||
            (url.shortCode && url.shortCode.toLowerCase().includes(query)) ||
            (url.title && url.title.toLowerCase().includes(query))
        );
    } else {
        filteredUrls = [...allUrls];
    }

    applySort();
    renderTable();
    renderStats();

    // No pagination anymore
    if (pagination) pagination.innerHTML = '';
}

function handleSort() {
    applySort();
    renderTable();
    renderStats();
}

function applySort() {
    const sortValue = sortBy.value;

    filteredUrls.sort((a, b) => {
        switch (sortValue) {
            case 'created_desc':
                return new Date(b.created_at) - new Date(a.created_at);
            case 'created_asc':
                return new Date(a.created_at) - new Date(b.created_at);
            case 'clicks_desc':
                return (b.clicks || 0) - (a.clicks || 0);
            case 'clicks_asc':
                return (a.clicks || 0) - (b.clicks || 0);
            default:
                return 0;
        }
    });
}

function renderTable() {
    const pageUrls = filteredUrls;

    if (pageUrls.length === 0) {
        urlsTable.innerHTML = `
            <tr>
                <td colspan="9" style="text-align: center; padding: 40px;">
                    <i class="fas fa-inbox" style="font-size: 3rem; margin-bottom: 15px; display: block;"></i>
                    No URLs found
                </td>
            </tr>
        `;
        return;
    }

    urlsTable.innerHTML = pageUrls.map((url, index) => {
        const serial = index + 1;

        const shortCode = url.short_code || url.shortCode || '';
        const originalUrl = url.original_url || url.url || '';
        const title = url.title || '';
        const clicks = url.clicks || 0;
        const createdAt = url.created_at || url.createdAt || '';
        const expiresAt = url.expires_at || url.expiresAt || '';
        const id = url.id || url._id || '';
        const isActive = url.active === true || url.active === 1;

        return `
        <tr>
            <td>${serial}</td>
            <td>
                <a href="${originalUrl}" target="_blank" class="original-url-link">
                    ${truncateUrl(originalUrl, 50)}
                </a>
            </td>
            <td><code>${shortCode}</code></td>
            <td>
                <a href="http://localhost:8080/${shortCode}" target="_blank" class="short-url-link">
                    localhost:8080/${shortCode}
                </a>
            </td>
            <td>${truncateUrl(title, 30)}</td>
            <td>${formatDate(createdAt)}</td>
            <td>${expiresAt ? formatDate(expiresAt) : '-'}</td>
            <td>
                <span class="status-badge ${isActive ? 'status-active' : 'status-inactive'}">
                    ${isActive ? 'Active' : 'Inactive'}
                </span>
            </td>
            <td class="actions">
                <button class="btn-link" onclick="copyUrl('${shortCode}')" title="Copy">
                    <i class="fas fa-copy"></i>
                </button>
                <button class="btn-link" onclick="viewAnalytics('${shortCode}')" title="Analytics">
                    <i class="fas fa-chart-line"></i>
                </button>
                <button class="btn-link" onclick="deleteUrl('${id}')" title="Delete">
                    <i class="fas fa-trash"></i>
                </button>
            </td>
        </tr>
        `;
    }).join('');
}

async function renderStats() {
    const token = localStorage.getItem('token');
    if (!token) return;

    try {
        const urlsArray = allUrls;

        const totalUrls = urlsArray.length;
        totalUrlsEl.textContent = totalUrls;

        // Enrich each URL with totalClicks from analytics
        const urlsWithClicks = await Promise.all(
            urlsArray.map(async (u) => {
                const shortCode = u.shortCode || u.short_code;
                try {
                    const res = await fetch(`${API_BASE_URL}/short-code/analytics/${shortCode}`, {
                        headers: {
                            'Authorization': `Bearer ${token}`
                        }
                    });
                    if (res.ok) {
                        const analytics = await res.json();
                        const clicks = analytics.totalClicks || analytics.total_clicks || 0;
                        return { ...u, totalClicks: clicks };
                    }
                } catch {
                    // ignore
                }
                return { ...u, totalClicks: 0 };
            })
        );

        const totalClicks = urlsWithClicks.reduce((sum, u) => sum + (u.totalClicks || 0), 0);
        totalClicksEl.textContent = totalClicks;

        // Get recent clicks for top N URLs to compute today's clicks
        const sortedByClicks = [...urlsWithClicks].sort((a, b) => b.totalClicks - a.totalClicks);
        const topN = Math.min(sortedByClicks.length, 20);
        const shortCodesToFetch = sortedByClicks.slice(0, topN).map(u => u.shortCode || u.short_code);

        const allClicks = [];

        await Promise.all(
            shortCodesToFetch.map(async (shortCode) => {
                try {
                    const res = await fetch(`${API_BASE_URL}/short-code/analytics/${shortCode}/recent`, {
                        headers: {
                            'Authorization': `Bearer ${token}`
                        }
                    });
                    if (res.ok) {
                        const clicks = await res.json();
                        if (Array.isArray(clicks)) {
                            allClicks.push(...clicks);
                        }
                    }
                } catch {
                    // ignore
                }
            })
        );

        const now = new Date();
        const todayStart = new Date(now.getFullYear(), now.getMonth(), now.getDate());

        const clicksToday = allClicks.filter(c => {
            const ts = c.clickedAt || c.clicked_at || c.timestamp || c.created_at;
            if (!ts) return false;
            const d = new Date(ts);
            return d >= todayStart;
        }).length;

        todayClicksEl.textContent = clicksToday;

        // Top-performing URL
        let topUrl = null;
        let topClicks = 0;

        urlsWithClicks.forEach(u => {
            if (u.totalClicks > topClicks) {
                topClicks = u.totalClicks;
                topUrl = u;
            }
        });

        if (topUrlEl) {
            if (topUrl && topClicks > 0) {
                const shortCode = topUrl.shortCode || topUrl.short_code || '';
                topUrlEl.textContent = shortCode || '-';
            } else {
                topUrlEl.textContent = '-';
            }
        }
    } catch (error) {
        console.error('Error loading stats:', error);
    }
}

window.copyUrl = function(shortCode) {
    const url = `http://localhost:8080/${shortCode}`;
    navigator.clipboard.writeText(url).then(() => {
        showToast('Copied!', 'success');
    });
};

window.viewAnalytics = function(shortCode) {
    window.location.href = `/pages/analytics.html?shortCode=${shortCode}`;
};

window.deleteUrl = async function(id) {
    if (!confirm('Are you sure you want to delete this URL?')) return;

    const token = localStorage.getItem('token');
    if (!token) {
        showToast('Please log in again', 'error');
        window.location.href = '/pages/login.html';
        return;
    }

    try {
        const response = await fetch(`${API_BASE_URL}/short-code/urls/${id}`, {
            method: 'DELETE',
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (!response.ok) throw new Error('Failed to delete');

        showToast('URL deleted!', 'success');
        loadUrls();

    } catch (error) {
        showToast(error.message, 'error');
    }
};

function handleLogout() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    window.location.href = '/pages/login.html';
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