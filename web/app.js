// API Base URL
const API_BASE_URL = '/api';

// State
let currentPage = 1;
let currentSearchParams = {
    keyword: '',
    type: '',
    sort_by: 'relevance',
    page_size: 10
};

// DOM Elements
const searchInput = document.getElementById('searchInput');
const searchBtn = document.getElementById('searchBtn');
const typeFilter = document.getElementById('typeFilter');
const sortBy = document.getElementById('sortBy');
const pageSize = document.getElementById('pageSize');
const syncBtn = document.getElementById('syncBtn');
const clearBtn = document.getElementById('clearBtn');
const syncIcon = document.getElementById('syncIcon');
const loading = document.getElementById('loading');
const results = document.getElementById('results');
const pagination = document.getElementById('pagination');
const statsSection = document.getElementById('statsSection');
const totalResults = document.getElementById('totalResults');
const currentPageEl = document.getElementById('currentPage');
const totalPages = document.getElementById('totalPages');

// Event Listeners
searchBtn.addEventListener('click', performSearch);
searchInput.addEventListener('keypress', (e) => {
    if (e.key === 'Enter') {
        performSearch();
    }
});
typeFilter.addEventListener('change', performSearch);
sortBy.addEventListener('change', performSearch);
pageSize.addEventListener('change', performSearch);
syncBtn.addEventListener('click', syncProviders);
clearBtn.addEventListener('click', clearContents);

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    showEmptyState();
});

// Perform Search
async function performSearch() {
    currentPage = 1;
    await fetchContents();
}

// Fetch Contents
async function fetchContents(page = 1) {
    currentSearchParams = {
        keyword: searchInput.value.trim(),
        type: typeFilter.value,
        sort_by: sortBy.value,
        page_size: parseInt(pageSize.value)
    };

    showLoading();

    try {
        const params = new URLSearchParams({
            ...currentSearchParams,
            page: page
        });

        const response = await fetch(`${API_BASE_URL}/contents/search?${params}`);
        
        if (!response.ok) {
            throw new Error('Arama başarısız oldu');
        }

        const data = await response.json();
        displayResults(data);
        displayPagination(data);
        updateStats(data);
        currentPage = page;
    } catch (error) {
        showError('Arama sırasında bir hata oluştu: ' + error.message);
        showEmptyState('Bir hata oluştu');
    }
}

// Display Results
function displayResults(data) {
    hideLoading();

    if (!data.contents || data.contents.length === 0) {
        showEmptyState(data.total === 0 ? 'Sonuç bulunamadı' : 'Bu sayfada içerik yok');
        return;
    }

    results.innerHTML = data.contents.map(content => createContentCard(content)).join('');
}

// Create Content Card
function createContentCard(content) {
    const isVideo = content.type === 'video';
    const typeIcon = isVideo ? '🎥' : '📄';
    const publishedDate = new Date(content.published_at).toLocaleDateString('tr-TR', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
    });

    return `
        <div class="content-card ${content.type}">
            <div class="content-header">
                <div>
                    <h3 class="content-title">${escapeHtml(content.title)}</h3>
                    <div class="content-meta">
                        <span class="meta-badge ${content.type}">
                            ${typeIcon} ${isVideo ? 'Video' : 'Metin'}
                        </span>
                        <span class="meta-badge provider">
                            📡 ${escapeHtml(content.provider_name)}
                        </span>
                    </div>
                </div>
                <div class="score-badge">
                    ⭐ ${content.final_score.toFixed(2)}
                </div>
            </div>
            
            <p class="content-description">${escapeHtml(content.description)}</p>
            
            <div class="content-stats">
                ${isVideo ? `
                    <div class="stat-item">
                        👁️ <strong>${formatNumber(content.views)}</strong> Görüntülenme
                    </div>
                    <div class="stat-item">
                        👍 <strong>${formatNumber(content.likes)}</strong> Beğeni
                    </div>
                ` : `
                    <div class="stat-item">
                        ⏱️ <strong>${content.reading_time}</strong> Dakika okuma
                    </div>
                    <div class="stat-item">
                        💬 <strong>${formatNumber(content.reactions)}</strong> Tepki
                    </div>
                `}
                <div class="stat-item">
                    📅 ${publishedDate}
                </div>
                <div class="stat-item">
                    📊 Temel Skor: <strong>${content.base_score.toFixed(2)}</strong>
                </div>
                <div class="stat-item">
                    🔥 Güncellik: <strong>+${content.recency_score.toFixed(2)}</strong>
                </div>
                <div class="stat-item">
                    💡 Etkileşim: <strong>+${content.engagement_score.toFixed(2)}</strong>
                </div>
            </div>
        </div>
    `;
}

// Display Pagination
function displayPagination(data) {
    if (data.total_pages <= 1) {
        pagination.style.display = 'none';
        return;
    }

    pagination.style.display = 'flex';

    const maxButtons = 7;
    let startPage = Math.max(1, data.page - Math.floor(maxButtons / 2));
    let endPage = Math.min(data.total_pages, startPage + maxButtons - 1);

    if (endPage - startPage < maxButtons - 1) {
        startPage = Math.max(1, endPage - maxButtons + 1);
    }

    let html = '';

    // Previous button
    html += `
        <button onclick="fetchContents(${data.page - 1})" ${data.page <= 1 ? 'disabled' : ''}>
            ← Önceki
        </button>
    `;

    // First page
    if (startPage > 1) {
        html += `<button onclick="fetchContents(1)">1</button>`;
        if (startPage > 2) {
            html += `<button disabled>...</button>`;
        }
    }

    // Page numbers
    for (let i = startPage; i <= endPage; i++) {
        html += `
            <button 
                onclick="fetchContents(${i})" 
                class="${i === data.page ? 'active' : ''}"
            >
                ${i}
            </button>
        `;
    }

    // Last page
    if (endPage < data.total_pages) {
        if (endPage < data.total_pages - 1) {
            html += `<button disabled>...</button>`;
        }
        html += `<button onclick="fetchContents(${data.total_pages})">${data.total_pages}</button>`;
    }

    // Next button
    html += `
        <button onclick="fetchContents(${data.page + 1})" ${data.page >= data.total_pages ? 'disabled' : ''}>
            Sonraki →
        </button>
    `;

    pagination.innerHTML = html;
}

// Update Stats
function updateStats(data) {
    statsSection.style.display = 'grid';
    totalResults.textContent = formatNumber(data.total);
    currentPageEl.textContent = data.page;
    totalPages.textContent = data.total_pages;
}

// Sync Providers
async function syncProviders() {
    if (!confirm('Provider\'lardan veri çekilecek. Devam etmek istiyor musunuz?')) {
        return;
    }

    syncBtn.disabled = true;
    syncIcon.classList.add('rotating');

    try {
        const response = await fetch(`${API_BASE_URL}/sync`, {
            method: 'POST'
        });

        if (!response.ok) {
            throw new Error('Senkronizasyon başarısız oldu');
        }

        const data = await response.json();
        showSuccess(data.message || 'Senkronizasyon başarılı!');
        
        // Arama yap
        if (currentSearchParams.keyword || currentSearchParams.type) {
            await fetchContents(currentPage);
        }
    } catch (error) {
        showError('Senkronizasyon hatası: ' + error.message);
    } finally {
        syncBtn.disabled = false;
        syncIcon.classList.remove('rotating');
    }
}

// Clear Contents
async function clearContents() {
    if (!confirm('TÜM İÇERİKLER SİLİNECEK! Devam etmek istiyor musunuz?')) {
        return;
    }

    clearBtn.disabled = true;

    try {
        const response = await fetch(`${API_BASE_URL}/contents`, {
            method: 'DELETE'
        });

        if (!response.ok) {
            throw new Error('Silme işlemi başarısız oldu');
        }

        showSuccess('Tüm içerikler silindi');
        showEmptyState();
        statsSection.style.display = 'none';
        pagination.style.display = 'none';
    } catch (error) {
        showError('Silme hatası: ' + error.message);
    } finally {
        clearBtn.disabled = false;
    }
}

// Show Loading
function showLoading() {
    loading.style.display = 'block';
    results.innerHTML = '';
    pagination.style.display = 'none';
}

// Hide Loading
function hideLoading() {
    loading.style.display = 'none';
}

// Show Empty State
function showEmptyState(message = 'Henüz içerik yok') {
    hideLoading();
    results.innerHTML = `
        <div class="empty-state">
            <div class="empty-state-icon">📦</div>
            <h3>${message}</h3>
            <p>Provider'ları senkronize ederek içerik ekleyebilirsiniz.</p>
        </div>
    `;
    pagination.style.display = 'none';
}

// Toast Notifications
function showToast(message, type = 'info') {
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.textContent = message;
    document.body.appendChild(toast);

    setTimeout(() => {
        toast.remove();
    }, 3000);
}

function showSuccess(message) {
    showToast(message, 'success');
}

function showError(message) {
    showToast(message, 'error');
}

// Utility Functions
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatNumber(num) {
    return new Intl.NumberFormat('tr-TR').format(num);
}

