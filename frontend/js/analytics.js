const API_BASE_URL = 'http://localhost:8080/api/v1';

// No default short code – user will enter it, or it can come from ?shortCode=
const DEFAULT_SHORT_CODE = '';

const shortCodeInput = document.getElementById('shortCodeInput');
const loadAnalyticsBtn = document.getElementById('loadAnalyticsBtn');

const analyticsOverview = document.getElementById('analyticsOverview');
const clickTrendsSection = document.getElementById('clickTrendsSection');
const monthlySection = document.getElementById('monthlySection');
const recentClicksSection = document.getElementById('recentClicksSection');
const shortUrlLink = document.getElementById('shortUrlLink');
const originalUrlDisplay = document.getElementById('originalUrlDisplay');
const copyShortUrl = document.getElementById('copyShortUrl');
const totalClicksStat = document.getElementById('totalClicksStat');
const uniqueVisitors = document.getElementById('uniqueVisitors');
const lastClickDate = document.getElementById('lastClickDate');
const avgClicksPerDay = document.getElementById('avgClicksPerDay');
const monthlyTable = document.getElementById('monthlyTable');
const recentClicksTable = document.getElementById('recentClicksTable');
const userNameEl = document.getElementById('userName');
const logoutBtn = document.getElementById('logoutBtn');

let currentShortCode = null;
let clickChart = null;

document.addEventListener('DOMContentLoaded', () => {
    loadUser();

    const params = new URLSearchParams(window.location.search);
    const shortCode = params.get('shortCode') || DEFAULT_SHORT_CODE;

    shortCodeInput.value = shortCode;

    if (shortCode) {
        loadAnalytics(shortCode);
    }
});

loadAnalyticsBtn.addEventListener('click', () => {
    const shortCode = shortCodeInput.value.trim();
    if (!shortCode) {
        showToast('Please enter a short code', 'error');
        return;
    }
    loadAnalytics(shortCode);
});

copyShortUrl.addEventListener('click', handleCopy);
logoutBtn.addEventListener('click', handleLogout);

function loadUser() {
    const user = localStorage.getItem('user');
    if (user) {
        const userData = JSON.parse(user);
        userNameEl.textContent = userData.name || userData.email;
    } else {
        window.location.href = 'pages/login.html';
    }
}

async function loadAnalytics(shortCode) {
    currentShortCode = shortCode;

    try {
        const token = localStorage.getItem('token');

        const fullShortUrl = `http://localhost:8080/${shortCode}`;
        shortUrlLink.href = fullShortUrl;
        shortUrlLink.textContent = fullShortUrl;
        originalUrlDisplay.textContent = 'Original URL (from backend)';

        const analyticsResponse = await fetch(`${API_BASE_URL}/short-code/analytics/${shortCode}`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        let analyticsData = { shortCode: shortCode, totalClicks: 0 };
        if (analyticsResponse.ok) {
            analyticsData = await analyticsResponse.json();
        } else {
            console.error('GetAnalytics error status:', analyticsResponse.status);
        }

        const totalClicks = analyticsData.totalClicks ?? analyticsData.total_clicks ?? 0;
        totalClicksStat.textContent = totalClicks;

        // Fetch recent clicks first so we can compute unique visitors from real data
        const recentClicks = await fetchRecentClicks(shortCode);
        loadRecentClicks(recentClicks);

        // Compute estimated unique visitors based on distinct IPs
        const uniqueIps = new Set(
            (recentClicks || []).map(c => c.ip || c.ip_address || 'unknown')
        );
        const estimatedUniqueVisitors = uniqueIps.size;

        uniqueVisitors.textContent = estimatedUniqueVisitors;

        // Avg clicks per day: simple version = totalClicks / days since first click
        let avgClicks = 0;
        if (recentClicks && recentClicks.length > 0) {
            const now = new Date();
            const firstClickDate = new Date(
                recentClicks[recentClicks.length - 1].clickedAt ||
                recentClicks[recentClicks.length - 1].clicked_at ||
                recentClicks[recentClicks.length - 1].timestamp ||
                recentClicks[recentClicks.length - 1].created_at
            );
            const diffMs = now - firstClickDate;
            const diffDays = Math.max(1, Math.ceil(diffMs / (1000 * 60 * 60 * 24)));
            avgClicks = Math.round(totalClicks / diffDays);
        }
        avgClicksPerDay.textContent = avgClicks;

        analyticsOverview.style.display = 'block';
        monthlySection.style.display = 'block';
        recentClicksSection.style.display = 'block';

        const lastClick = recentClicks && recentClicks.length > 0 ? recentClicks[0] : null;
        const lastClickTs = lastClick
            ? (lastClick.clickedAt || lastClick.clicked_at || lastClick.timestamp || lastClick.created_at)
            : null;

        lastClickDate.textContent = lastClickTs ? formatDate(lastClickTs) : '-';

        await loadMonthlyClicks(shortCode);
        await loadClickTrends(shortCode);

    } catch (error) {
        console.error('Error loading analytics:', error);
        showToast('Failed to load analytics: ' + error.message, 'error');
    }
}

async function fetchRecentClicks(shortCode) {
    try {
        const token = localStorage.getItem('token');
        const response = await fetch(`${API_BASE_URL}/short-code/analytics/${shortCode}/recent`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (!response.ok) {
            console.error('GetRecentClicks error status:', response.status);
            return [];
        }

        const data = await response.json();
        return Array.isArray(data) ? data : (data.recent_clicks || data.items || []);
    } catch (error) {
        console.error('Error fetching recent clicks:', error);
        return [];
    }
}

async function loadMonthlyClicks(shortCode) {
    try {
        const token = localStorage.getItem('token');
        const response = await fetch(`${API_BASE_URL}/short-code/analytics/${shortCode}/monthly`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        let monthlyData = [];

        if (response.ok) {
            const data = await response.json();

            monthlyData = Array.isArray(data.monthlyData) ? data.monthlyData : [];
        } else {
            console.error('GetMonthlyClicks error status:', response.status);
        }

        if (!Array.isArray(monthlyData) || monthlyData.length === 0) {
            const now = new Date();
            monthlyData = [{
                month: now.toLocaleString('default', { month: 'long' }),
                totalClicks: 0
            }];
        }

        monthlyTable.innerHTML = monthlyData.map(item => {
            const month = item.month || 'Unknown';
            const year = new Date().getFullYear();
            const clicks = item.totalClicks ?? 0;

            return `
                <tr>
                    <td>${month}</td>
                    <td>${year}</td>
                    <td>${clicks}</td>
                </tr>
            `;
        }).join('');

    } catch (error) {
        console.error('Error loading monthly clicks:', error);
    }
}

function loadRecentClicks(clicks) {
    if (!clicks || clicks.length === 0) {
        recentClicksTable.innerHTML = `
            <tr>
                <td colspan="3" style="text-align: center; color: var(--text-secondary);">
                    No recent clicks
                </td>
            </tr>
        `;
        return;
    }

    recentClicksTable.innerHTML = clicks.slice(0, 10).map(click => {
        const ts = click.clickedAt || click.clicked_at || click.timestamp || click.created_at;
        const ip = click.ip || click.ip_address || 'N/A';
        const ref = click.referrer || click.referer || 'Direct';

        return `
            <tr>
                <td>${formatDate(ts)}</td>
                <td>${ip}</td>
                <td>${ref}</td>
            </tr>
        `;
    }).join('');
}

async function loadClickTrends(shortCode) {
    try {
        const token = localStorage.getItem('token');
        const response = await fetch(`${API_BASE_URL}/short-code/analytics/${shortCode}/recent`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        let recentData = [];
        if (response.ok) {
            const data = await response.json();
            recentData = Array.isArray(data) ? data : (data.recent_clicks || data.items || []);
        } else {
            console.error('GetRecentClicks error status:', response.status);
        }

        const last7Days = {};
        for (let i = 6; i >= 0; i--) {
            const date = new Date();
            date.setDate(date.getDate() - i);
            const dateStr = date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
            last7Days[dateStr] = 0;
        }

        recentData.forEach(click => {
            const ts = click.clickedAt || click.clicked_at || click.timestamp || click.created_at;
            if (!ts) return;

            const date = new Date(ts);
            if (isNaN(date.getTime())) return;

            const dateStr = date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
            if (last7Days[dateStr] !== undefined) {
                last7Days[dateStr]++;
            }
        });

        const ctx = document.getElementById('clickTrendsChart').getContext('2d');

        if (clickChart) {
            clickChart.destroy();
        }

        clickTrendsSection.style.display = 'block';

        clickChart = new Chart(ctx, {
            type: 'line',
            data: {
                labels: Object.keys(last7Days),
                datasets: [{
                    label: 'Clicks',
                    data: Object.values(last7Days),
                    borderColor: '#4f46e5',
                    backgroundColor: 'rgba(79, 70, 229, 0.1)',
                    tension: 0.4,
                    fill: true
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { display: false }
                },
                scales: {
                    y: {
                        beginAtZero: true,
                        ticks: { stepSize: 1 }
                    }
                }
            }
        });

    } catch (error) {
        console.error('Error loading click trends:', error);
    }
}

function handleCopy() {
    const url = shortUrlLink.textContent;
    navigator.clipboard.writeText(url).then(() => {
        showToast('Copied!', 'success');
    });
}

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
    if (!dateString) return '-';
    const date = new Date(dateString);
    if (isNaN(date.getTime())) return dateString;
    return date.toLocaleString('en-US', {
        month: 'short',
        day: 'numeric',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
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