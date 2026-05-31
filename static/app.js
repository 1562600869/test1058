const API_BASE = '/api';

let members = [];
let bugs = [];

document.addEventListener('DOMContentLoaded', () => {
    initTabs();
    initForms();
    loadMembers();
    loadBugs();
    loadLeaderboard();
    loadMonthlyStats();
});

function initTabs() {
    const tabBtns = document.querySelectorAll('.tab-btn');
    tabBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const tab = btn.dataset.tab;
            showTab(tab);
        });
    });
}

function showTab(tabName) {
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.tab === tabName);
    });
    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.toggle('active', content.id === tabName);
    });
}

function initForms() {
    document.getElementById('memberForm').addEventListener('submit', addMember);
    document.getElementById('bugForm').addEventListener('submit', submitBug);
    document.getElementById('reviewForm').addEventListener('submit', submitReview);
}

async function loadMembers() {
    try {
        const res = await fetch(`${API_BASE}/members`);
        members = await res.json();
        renderMembersTable();
        renderSubmitterSelect();
    } catch (err) {
        showToast('加载成员失败', 'error');
    }
}

function renderMembersTable() {
    const tbody = document.getElementById('membersTable');
    tbody.innerHTML = members.map(m => `
        <tr>
            <td>${m.id}</td>
            <td>${m.name}</td>
            <td>${m.group}</td>
            <td>
                <button class="btn btn-danger btn-sm" onclick="deleteMember(${m.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function renderSubmitterSelect() {
    const select = document.getElementById('submitterSelect');
    select.innerHTML = '<option value="">请选择提交者</option>' +
        members.map(m => `<option value="${m.id}">${m.name} (${m.group})</option>`).join('');
}

async function loadBugs() {
    try {
        const res = await fetch(`${API_BASE}/bugs`);
        bugs = await res.json();
        renderBugsTable();
    } catch (err) {
        showToast('加载Bug列表失败', 'error');
    }
}

function renderBugsTable() {
    const filter = document.getElementById('statusFilter').value;
    const filtered = filter === 'all' ? bugs : bugs.filter(b => b.status === filter);
    
    const tbody = document.getElementById('bugsTable');
    tbody.innerHTML = filtered.map(b => `
        <tr>
            <td>${b.id}</td>
            <td>${b.submitter}</td>
            <td>${b.title}</td>
            <td><span class="severity-${b.severity.toLowerCase()}">${b.severity}</span></td>
            <td>${b.points}</td>
            <td><span class="status-${b.status}">${getStatusText(b.status)}</span></td>
            <td>${b.created_at}</td>
            <td>
                ${b.status === 'pending' ? `
                    <button class="btn btn-success btn-sm" onclick="showReviewModal(${b.id}, '${b.title}')">审核</button>
                ` : '-'}
            </td>
        </tr>
    `).join('');
}

function getStatusText(status) {
    const map = {
        'pending': '待审核',
        'approved': '已通过',
        'rejected': '已拒绝'
    };
    return map[status] || status;
}

async function loadLeaderboard() {
    try {
        const res = await fetch(`${API_BASE}/leaderboard`);
        const data = await res.json();
        renderLeaderboard(data);
    } catch (err) {
        showToast('加载排行榜失败', 'error');
    }
}

function renderLeaderboard(data) {
    const tbody = document.getElementById('leaderboardTable');
    tbody.innerHTML = data.map(e => `
        <tr>
            <td><span class="${e.rank <= 3 ? 'rank-' + e.rank : ''}">${e.rank}</span></td>
            <td>${e.name}</td>
            <td>${e.group}</td>
            <td><strong>${e.points}</strong></td>
            <td>${e.total}</td>
            <td>${e.passed}</td>
            <td>${e.pass_rate}</td>
            <td>
                <button class="btn btn-sm" onclick="showMemberHistory(${e.id})">查看详情</button>
            </td>
        </tr>
    `).join('');
}

async function loadMonthlyStats() {
    try {
        const res = await fetch(`${API_BASE}/stats/monthly`);
        const stats = await res.json();
        document.getElementById('statP0').textContent = stats.p0;
        document.getElementById('statP1').textContent = stats.p1;
        document.getElementById('statP2').textContent = stats.p2;
        document.getElementById('statP3').textContent = stats.p3;
    } catch (err) {
        showToast('加载统计数据失败', 'error');
    }
}

async function showMemberHistory(memberId) {
    try {
        const res = await fetch(`${API_BASE}/member/history?id=${memberId}`);
        const data = await res.json();
        
        document.getElementById('memberSummary').innerHTML = `
            <h3>${data.member.name} (${data.member.group})</h3>
            <div class="summary-stats">
                <div class="summary-stat">
                    <div class="summary-stat-value">${data.points}</div>
                    <div class="summary-stat-label">累计积分</div>
                </div>
                <div class="summary-stat">
                    <div class="summary-stat-value">${data.total}</div>
                    <div class="summary-stat-label">提交总数</div>
                </div>
                <div class="summary-stat">
                    <div class="summary-stat-value">${data.passed}</div>
                    <div class="summary-stat-label">通过数</div>
                </div>
                <div class="summary-stat">
                    <div class="summary-stat-value">${data.pass_rate}</div>
                    <div class="summary-stat-label">通过率</div>
                </div>
            </div>
        `;
        
        document.getElementById('memberHistoryTable').innerHTML = data.bugs.map(b => `
            <tr>
                <td>${b.id}</td>
                <td>${b.title}</td>
                <td><span class="severity-${b.severity.toLowerCase()}">${b.severity}</span></td>
                <td>${b.points}</td>
                <td><span class="status-${b.status}">${getStatusText(b.status)}</span></td>
                <td>${b.reason || '-'}</td>
                <td>${b.created_at}</td>
            </tr>
        `).join('');
        
        showTab('memberHistory');
    } catch (err) {
        showToast('加载成员历史失败', 'error');
    }
}

async function addMember(e) {
    e.preventDefault();
    const name = document.getElementById('memberName').value;
    const group = document.getElementById('memberGroup').value;
    
    try {
        const res = await fetch(`${API_BASE}/members`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, group })
        });
        
        if (res.ok) {
            closeModal('memberModal');
            document.getElementById('memberForm').reset();
            loadMembers();
            showToast('成员添加成功', 'success');
        } else {
            showToast('成员添加失败', 'error');
        }
    } catch (err) {
        showToast('成员添加失败', 'error');
    }
}

async function deleteMember(id) {
    if (!confirm('确定要删除该成员吗？')) return;
    
    try {
        const res = await fetch(`${API_BASE}/members?id=${id}`, {
            method: 'DELETE'
        });
        
        if (res.ok) {
            loadMembers();
            loadLeaderboard();
            showToast('成员删除成功', 'success');
        } else {
            showToast('成员删除失败', 'error');
        }
    } catch (err) {
        showToast('成员删除失败', 'error');
    }
}

async function submitBug(e) {
    e.preventDefault();
    const submitterId = parseInt(document.getElementById('submitterSelect').value);
    const title = document.getElementById('bugTitle').value;
    const severity = document.getElementById('severitySelect').value;
    
    try {
        const res = await fetch(`${API_BASE}/bugs`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                submitter_id: submitterId,
                title,
                severity
            })
        });
        
        if (res.ok) {
            document.getElementById('bugForm').reset();
            loadBugs();
            loadLeaderboard();
            loadMonthlyStats();
            showToast('Bug提交成功', 'success');
        } else {
            showToast('Bug提交失败', 'error');
        }
    } catch (err) {
        showToast('Bug提交失败', 'error');
    }
}

function showReviewModal(bugId, bugTitle) {
    document.getElementById('reviewBugId').value = bugId;
    document.getElementById('reviewBugTitle').textContent = `Bug: ${bugTitle}`;
    document.getElementById('reviewReason').value = '';
    document.getElementById('reviewModal').classList.add('show');
}

async function submitReview(e) {
    e.preventDefault();
    const id = parseInt(document.getElementById('reviewBugId').value);
    const status = document.getElementById('reviewStatus').value;
    const reason = document.getElementById('reviewReason').value;
    
    if (status === 'rejected' && !reason.trim()) {
        showToast('拒绝时必须填写原因', 'error');
        return;
    }
    
    try {
        const res = await fetch(`${API_BASE}/review`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ id, status, reason })
        });
        
        if (res.ok) {
            closeModal('reviewModal');
            loadBugs();
            loadLeaderboard();
            loadMonthlyStats();
            showToast('审核提交成功', 'success');
        } else {
            showToast('审核提交失败', 'error');
        }
    } catch (err) {
        showToast('审核提交失败', 'error');
    }
}

function showAddMemberModal() {
    document.getElementById('memberModal').classList.add('show');
}

function closeModal(modalId) {
    document.getElementById(modalId).classList.remove('show');
}

function showToast(message, type = 'success') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = `toast ${type} show`;
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

window.addEventListener('click', (e) => {
    if (e.target.classList.contains('modal')) {
        e.target.classList.remove('show');
    }
});
