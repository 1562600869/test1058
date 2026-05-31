const API_BASE = '/api';

let members = [];
let challenges = [];

document.addEventListener('DOMContentLoaded', () => {
    initTabs();
    initForms();
    setDefaultDates();
    loadAllData();
});

function setDefaultDates() {
    const now = new Date();
    const monthStr = now.toISOString().slice(0, 7);
    document.getElementById('challengeMonth').value = monthStr;
    document.getElementById('recordDate').value = now.toISOString().slice(0, 10);
    
    const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0);
    document.getElementById('challengeDeadline').value = lastDay.toISOString().slice(0, 10);
}

function initTabs() {
    const tabBtns = document.querySelectorAll('.tab-btn');
    tabBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const tab = btn.dataset.tab;
            showTab(tab);
            if (tab === 'challenges') loadChallenges();
            if (tab === 'members') loadMembers();
            if (tab === 'signup') {
                loadChallenges();
                loadMembers();
            }
            if (tab === 'records') {
                loadChallenges();
                loadMembers();
                loadRideRecords();
            }
            if (tab === 'leaderboard') loadChallenges();
            if (tab === 'achieved') loadChallenges();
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
    document.getElementById('challengeForm').addEventListener('submit', addChallenge);
    document.getElementById('signupForm').addEventListener('submit', addSignup);
    document.getElementById('recordForm').addEventListener('submit', addRideRecord);
}

async function loadAllData() {
    await Promise.all([
        loadChallenges(),
        loadMembers()
    ]);
}

async function loadMembers() {
    try {
        const res = await fetch(`${API_BASE}/members`);
        members = await res.json();
        renderMembersTable();
        renderMemberSelects();
    } catch (err) {
        showToast('加载成员失败', 'error');
    }
}

function renderMembersTable() {
    const tbody = document.getElementById('membersTable');
    tbody.innerHTML = members.map(m => `
        <tr>
            <td>${m.id}</td>
            <td>${m.nickname}</td>
            <td><span class="bike-type bike-${m.bike_type}">${m.bike_type}</span></td>
            <td>-</td>
        </tr>
    `).join('');
}

function renderMemberSelects() {
    const options = members.map(m => `<option value="${m.id}">${m.nickname} (${m.bike_type})</option>`).join('');
    
    document.getElementById('signupMemberSelect').innerHTML = '<option value="">请选择成员</option>' + options;
    document.getElementById('recordMemberSelect').innerHTML = '<option value="">请选择成员</option>' + options;
    document.getElementById('recordFilterMember').innerHTML = '<option value="">全部成员</option>' + options;
}

async function loadChallenges() {
    try {
        const res = await fetch(`${API_BASE}/challenges`);
        challenges = await res.json();
        renderChallengesGrid();
        renderChallengeSelects();
    } catch (err) {
        showToast('加载挑战失败', 'error');
    }
}

function renderChallengesGrid() {
    const grid = document.getElementById('challengesGrid');
    if (challenges.length === 0) {
        grid.innerHTML = '<div class="empty-state">暂无挑战，点击右上角发起第一个挑战吧！</div>';
        return;
    }
    grid.innerHTML = challenges.map(c => {
        const isPast = new Date(c.signup_deadline) < new Date();
        return `
            <div class="challenge-card ${isPast ? 'past' : ''}">
                <div class="challenge-month">${c.month}</div>
                <div class="challenge-target">🎯 ${c.target_km} km</div>
                <div class="challenge-deadline">报名截止: ${c.signup_deadline}</div>
                <div class="challenge-status ${isPast ? 'status-closed' : 'status-open'}">
                    ${isPast ? '已截止' : '报名中'}
                </div>
            </div>
        `;
    }).join('');
}

function renderChallengeSelects() {
    const options = challenges.map(c => `<option value="${c.id}">${c.month} - ${c.target_km}km</option>`).join('');
    const optionsWithEmpty = '<option value="">请选择挑战</option>' + options;
    
    document.getElementById('signupChallengeSelect').innerHTML = optionsWithEmpty;
    document.getElementById('signupFilterChallenge').innerHTML = '<option value="">选择挑战查看报名</option>' + options;
    document.getElementById('recordFilterChallenge').innerHTML = '<option value="">全部挑战</option>' + options;
    document.getElementById('leaderboardChallengeSelect').innerHTML = optionsWithEmpty;
    document.getElementById('achievedChallengeSelect').innerHTML = optionsWithEmpty;
}

async function loadSignups() {
    const challengeId = document.getElementById('signupFilterChallenge').value;
    const tbody = document.getElementById('signupsTable');
    
    if (!challengeId) {
        tbody.innerHTML = '<tr><td colspan="3" class="empty-cell">请选择挑战查看报名成员</td></tr>';
        return;
    }

    try {
        const res = await fetch(`${API_BASE}/signups?challenge_id=${challengeId}`);
        const signups = await res.json();
        
        if (signups.length === 0) {
            tbody.innerHTML = '<tr><td colspan="3" class="empty-cell">暂无成员报名</td></tr>';
            return;
        }
        
        tbody.innerHTML = signups.map(s => `
            <tr>
                <td>${s.member_name}</td>
                <td><span class="bike-type bike-${s.bike_type}">${s.bike_type}</span></td>
                <td>${s.signed_up_at}</td>
            </tr>
        `).join('');
    } catch (err) {
        showToast('加载报名列表失败', 'error');
    }
}

async function loadRideRecords() {
    const challengeId = document.getElementById('recordFilterChallenge').value;
    const memberId = document.getElementById('recordFilterMember').value;
    const tbody = document.getElementById('recordsTable');

    let url = `${API_BASE}/ride-records?`;
    if (challengeId) url += `challenge_id=${challengeId}&`;
    if (memberId) url += `member_id=${memberId}&`;

    try {
        const res = await fetch(url);
        const records = await res.json();
        
        if (records.length === 0) {
            tbody.innerHTML = '<tr><td colspan="6" class="empty-cell">暂无骑行记录</td></tr>';
            return;
        }
        
        tbody.innerHTML = records.map(r => `
            <tr>
                <td>${r.member_name}</td>
                <td>${r.challenge_month}</td>
                <td>${r.ride_date}</td>
                <td><strong>${r.distance_km}</strong></td>
                <td>${r.route_desc || '-'}</td>
                <td>${r.created_at}</td>
            </tr>
        `).join('');
    } catch (err) {
        showToast('加载骑行记录失败', 'error');
    }
}

async function loadLeaderboard() {
    const challengeId = document.getElementById('leaderboardChallengeSelect').value;
    const tbody = document.getElementById('leaderboardTable');
    
    if (!challengeId) {
        tbody.innerHTML = '<tr><td colspan="7" class="empty-cell">请选择挑战查看排行榜</td></tr>';
        return;
    }

    try {
        const res = await fetch(`${API_BASE}/leaderboard?challenge_id=${challengeId}`);
        const entries = await res.json();
        
        if (entries.length === 0) {
            tbody.innerHTML = '<tr><td colspan="7" class="empty-cell">暂无排行数据</td></tr>';
            return;
        }
        
        tbody.innerHTML = entries.map(e => {
            const progressClass = e.progress >= 100 ? 'progress-complete' : e.progress >= 50 ? 'progress-half' : '';
            return `
                <tr>
                    <td><span class="rank ${e.rank <= 3 ? 'rank-' + e.rank : ''}">${e.rank}</span></td>
                    <td>${e.member_name}</td>
                    <td><span class="bike-type bike-${e.bike_type}">${e.bike_type}</span></td>
                    <td><strong>${e.total_km.toFixed(1)}</strong></td>
                    <td>${e.target_km}</td>
                    <td>
                        <div class="progress-bar">
                            <div class="progress-fill ${progressClass}" style="width: ${Math.min(e.progress, 100)}%"></div>
                            <span class="progress-text">${e.progress.toFixed(1)}%</span>
                        </div>
                    </td>
                    <td>${e.ride_count}</td>
                </tr>
            `;
        }).join('');
    } catch (err) {
        showToast('加载排行榜失败', 'error');
    }
}

async function loadAchieved() {
    const challengeId = document.getElementById('achievedChallengeSelect').value;
    const container = document.getElementById('achievedCards');
    
    if (!challengeId) {
        container.innerHTML = '<div class="empty-state">请选择挑战查看已达成目标的成员</div>';
        return;
    }

    try {
        const res = await fetch(`${API_BASE}/achieved?challenge_id=${challengeId}`);
        const achieved = await res.json();
        
        if (achieved.length === 0) {
            container.innerHTML = '<div class="empty-state">还没有成员达成目标，加油！💪</div>';
            return;
        }
        
        container.innerHTML = achieved.map((a, index) => `
            <div class="achieved-card">
                <div class="achieved-rank">🏆 第${index + 1}名</div>
                <div class="achieved-name">${a.member_name}</div>
                <div class="achieved-bike"><span class="bike-type bike-${a.bike_type}">${a.bike_type}</span></div>
                <div class="achieved-distance">${a.total_km.toFixed(1)} / ${a.target_km} km</div>
                <div class="achieved-badge">✅ 目标达成</div>
            </div>
        `).join('');
    } catch (err) {
        showToast('加载达成目标列表失败', 'error');
    }
}

async function addMember(e) {
    e.preventDefault();
    const nickname = document.getElementById('memberNickname').value.trim();
    const bikeType = document.getElementById('memberBikeType').value;
    
    try {
        const res = await fetch(`${API_BASE}/members`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ nickname, bike_type: bikeType })
        });
        
        const data = await res.json();
        if (res.ok) {
            closeModal('memberModal');
            document.getElementById('memberForm').reset();
            loadMembers();
            showToast('成员注册成功', 'success');
        } else {
            showToast(data.error || '注册失败', 'error');
        }
    } catch (err) {
        showToast('注册失败', 'error');
    }
}

async function addChallenge(e) {
    e.preventDefault();
    const month = document.getElementById('challengeMonth').value;
    const targetKm = parseFloat(document.getElementById('challengeTargetKm').value);
    const signupDeadline = document.getElementById('challengeDeadline').value;
    
    try {
        const res = await fetch(`${API_BASE}/challenges`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ month, target_km: targetKm, signup_deadline: signupDeadline })
        });
        
        const data = await res.json();
        if (res.ok) {
            closeModal('challengeModal');
            document.getElementById('challengeForm').reset();
            setDefaultDates();
            loadChallenges();
            showToast('挑战发起成功', 'success');
        } else {
            showToast(data.error || '发起失败', 'error');
        }
    } catch (err) {
        showToast('发起失败', 'error');
    }
}

async function addSignup(e) {
    e.preventDefault();
    const challengeId = parseInt(document.getElementById('signupChallengeSelect').value);
    const memberId = parseInt(document.getElementById('signupMemberSelect').value);
    
    try {
        const res = await fetch(`${API_BASE}/signups`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ challenge_id: challengeId, member_id: memberId })
        });
        
        const data = await res.json();
        if (res.ok) {
            document.getElementById('signupForm').reset();
            loadSignups();
            showToast('报名成功', 'success');
        } else {
            showToast(data.error || '报名失败', 'error');
        }
    } catch (err) {
        showToast('报名失败', 'error');
    }
}

async function addRideRecord(e) {
    e.preventDefault();
    const memberId = parseInt(document.getElementById('recordMemberSelect').value);
    const rideDate = document.getElementById('recordDate').value;
    const distanceKm = parseFloat(document.getElementById('recordDistance').value);
    const routeDesc = document.getElementById('recordRoute').value.trim();
    
    try {
        const res = await fetch(`${API_BASE}/ride-records`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                member_id: memberId,
                ride_date: rideDate,
                distance_km: distanceKm,
                route_desc: routeDesc
            })
        });
        
        const data = await res.json();
        if (res.ok) {
            document.getElementById('recordForm').reset();
            document.getElementById('recordDate').value = new Date().toISOString().slice(0, 10);
            loadRideRecords();
            showToast('骑行记录添加成功，已累计到当月挑战！', 'success');
        } else {
            showToast(data.error || '记录失败', 'error');
        }
    } catch (err) {
        showToast('记录失败', 'error');
    }
}

function showAddMemberModal() {
    document.getElementById('memberModal').classList.add('show');
}

function showAddChallengeModal() {
    document.getElementById('challengeModal').classList.add('show');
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
