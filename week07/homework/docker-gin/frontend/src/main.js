import './style.css';

// ============================================================
// API 配置
// ============================================================
const API_BASE = '/api';

// ============================================================
// 工具：Toast 通知
// ============================================================
function showToast(message, type = 'info') {
  const existing = document.querySelector('.toast');
  if (existing) existing.remove();

  const toast = document.createElement('div');
  toast.className = `toast toast-${type}`;
  toast.textContent = message;
  document.body.appendChild(toast);

  setTimeout(() => {
    toast.style.opacity = '0';
    toast.style.transition = 'opacity 0.3s';
    setTimeout(() => toast.remove(), 300);
  }, 3000);
}

// ============================================================
// 工具：带 JWT 认证的 API 请求
// ============================================================
async function request(endpoint, options = {}) {
  const token = localStorage.getItem('token');
  const headers = {
    'Content-Type': 'application/json',
    ...options.headers,
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const response = await fetch(`${API_BASE}${endpoint}`, {
    ...options,
    headers,
  });

  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || `请求失败，状态码 ${response.status}`);
  }

  return data;
}

// ============================================================
// 状态
// ============================================================
let currentUser = null;
let currentQueryResult = null;
let currentPage = 1;
const PAGE_SIZE = 10;

// ============================================================
// DOM 引用
// ============================================================
const app = document.getElementById('app');

// ============================================================
// 渲染：登录/注册页
// ============================================================
function renderAuthPage() {
  app.innerHTML = `
    <div class="auth-container">
      <div class="auth-card" id="authCard">
        <h2 id="authTitle">登录</h2>
        <div id="authForm">
          <div class="form-group">
            <label for="username">用户名</label>
            <input type="text" id="username" placeholder="请输入用户名" autocomplete="username" />
          </div>
          <div class="form-group">
            <label for="password">密码</label>
            <input type="password" id="password" placeholder="请输入密码" autocomplete="current-password" />
          </div>
          <div class="error-msg" id="authError"></div>
          <button class="btn btn-primary" id="authSubmitBtn">登录</button>
        </div>
        <div class="auth-switch">
          <span id="authSwitchText">还没有账号？ </span>
          <a id="authSwitchLink">注册</a>
        </div>
      </div>
    </div>
  `;

  let isLogin = true;

  const title = document.getElementById('authTitle');
  const submitBtn = document.getElementById('authSubmitBtn');
  const switchLink = document.getElementById('authSwitchLink');
  const switchText = document.getElementById('authSwitchText');
  const errorEl = document.getElementById('authError');
  const usernameInput = document.getElementById('username');
  const passwordInput = document.getElementById('password');

  function toggleMode() {
    isLogin = !isLogin;
    title.textContent = isLogin ? '登录' : '注册';
    submitBtn.textContent = isLogin ? '登录' : '注册';
    switchText.textContent = isLogin ? '还没有账号？ ' : '已有账号？ ';
    switchLink.textContent = isLogin ? '注册' : '登录';
    errorEl.textContent = '';
    usernameInput.value = '';
    passwordInput.value = '';
  }

  switchLink.addEventListener('click', toggleMode);

  submitBtn.addEventListener('click', async () => {
    const username = usernameInput.value.trim();
    const password = passwordInput.value.trim();

    if (!username || !password) {
      errorEl.textContent = '请填写所有字段';
      return;
    }

    submitBtn.disabled = true;
    submitBtn.textContent = '加载中...';
    errorEl.textContent = '';

    try {
      const endpoint = isLogin ? '/login' : '/register';
      const data = await request(endpoint, {
        method: 'POST',
        body: JSON.stringify({ username, password }),
      });

      if (isLogin) {
        // 登录成功 - 保存 Token 并显示主面板
        localStorage.setItem('token', data.token);
        localStorage.setItem('username', data.user.username);
        currentUser = data.user;
        showToast('登录成功！', 'success');
        renderMainPanel();
      } else {
        // 注册成功 - 切换到登录模式
        showToast('注册成功！请登录。', 'success');
        toggleMode();
      }
    } catch (err) {
      errorEl.textContent = err.message;
      showToast(err.message, 'error');
    } finally {
      submitBtn.disabled = false;
      submitBtn.textContent = isLogin ? '登录' : '注册';
    }
  });

  // 回车键提交
  passwordInput.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') submitBtn.click();
  });
}

// ============================================================
// 渲染：主面板
// ============================================================
function renderMainPanel() {
  const username = localStorage.getItem('username') || '用户';

  app.innerHTML = `
    <div class="main-panel active">
      <!-- 顶部导航栏 -->
      <div class="header">
        <h1>📚 英语学习助手</h1>
        <div class="header-right">
          <span class="user-info">👤 ${username}</span>
          <button class="logout-btn" id="logoutBtn">退出登录</button>
        </div>
      </div>

      <!-- 搜索区域 -->
      <div class="search-section">
        <div class="search-row">
          <div class="form-group">
            <label for="searchWord">查询单词</label>
            <input type="text" id="searchWord" placeholder="输入英文单词..." />
          </div>
          <div class="form-group">
            <label for="aiProvider">AI 模型</label>
            <select id="aiProvider">
              <option value="deepseek">DeepSeek</option>
              <option value="tongyi">通义千问</option>
            </select>
          </div>
          <button class="btn btn-primary" id="searchBtn">🔍 查询</button>
        </div>
      </div>

      <!-- 单词查询结果 -->
      <div class="word-result" id="wordResult">
        <div class="word-header">
          <div>
            <div class="word-title" id="resultWord"></div>
            <span class="word-badge" id="resultBadge"></span>
          </div>
        </div>
        <div class="definition" id="resultDefinition"></div>
        <div class="examples-title">例句：</div>
        <ul class="examples-list" id="resultExamples"></ul>
        <div class="save-section">
          <button class="btn btn-success" id="saveBtn">💾 保存单词</button>
        </div>
      </div>

      <!-- 单词列表 -->
      <div class="word-list-section">
        <h3>📖 我的单词本</h3>
        <div id="wordListContainer">
          <div class="word-list-empty">加载中...</div>
        </div>
        <div class="pagination" id="pagination">
          <button id="prevPageBtn" disabled>← 上一页</button>
          <span id="pageInfo">第 1 页</span>
          <button id="nextPageBtn">下一页 →</button>
        </div>
      </div>
    </div>
  `;

  // 事件监听
  document.getElementById('logoutBtn').addEventListener('click', handleLogout);
  document.getElementById('searchBtn').addEventListener('click', handleSearch);
  document.getElementById('saveBtn').addEventListener('click', handleSave);
  document.getElementById('prevPageBtn').addEventListener('click', () => loadWordList(currentPage - 1));
  document.getElementById('nextPageBtn').addEventListener('click', () => loadWordList(currentPage + 1));

  // 回车键搜索
  document.getElementById('searchWord').addEventListener('keydown', (e) => {
    if (e.key === 'Enter') handleSearch();
  });

  // 加载单词列表
  currentPage = 1;
  loadWordList(1);
}

// ============================================================
// 事件处理
// ============================================================

function handleLogout() {
  localStorage.removeItem('token');
  localStorage.removeItem('username');
  currentUser = null;
  currentQueryResult = null;
  showToast('已退出登录', 'info');
  renderAuthPage();
}

async function handleSearch() {
  const word = document.getElementById('searchWord').value.trim();
  const provider = document.getElementById('aiProvider').value;

  if (!word) {
    showToast('请输入要查询的单词', 'error');
    return;
  }

  const searchBtn = document.getElementById('searchBtn');
  searchBtn.disabled = true;
  searchBtn.textContent = '⏳ 查询中...';

  try {
    const data = await request(`/word/query?word=${encodeURIComponent(word)}&provider=${provider}`);

    const result = data.data;
    const source = data.source;

    // 显示结果
    const wordResult = document.getElementById('wordResult');
    document.getElementById('resultWord').textContent = result.word;

    const badge = document.getElementById('resultBadge');
    badge.textContent = source === 'database' ? '📦 来自数据库' : '🤖 来自 AI';
    badge.className = `word-badge ${source === 'database' ? 'badge-db' : 'badge-ai'}`;

    document.getElementById('resultDefinition').textContent = result.definition;

    const examplesList = document.getElementById('resultExamples');
    examplesList.innerHTML = '';
    if (result.examples && result.examples.length > 0) {
      result.examples.forEach((example) => {
        const li = document.createElement('li');
        li.textContent = example;
        examplesList.appendChild(li);
      });
    }

    // 保存当前查询结果
    currentQueryResult = {
      word: result.word,
      definition: result.definition,
      examples: result.examples || [],
      ai_provider: provider,
    };

    wordResult.classList.add('active');
    showToast(`单词已从${source === 'database' ? '数据库' : 'AI'}获取！`, 'success');
  } catch (err) {
    showToast(err.message, 'error');
  } finally {
    searchBtn.disabled = false;
    searchBtn.textContent = '🔍 查询';
  }
}

async function handleSave() {
  if (!currentQueryResult) {
    showToast('没有可保存的单词结果，请先查询单词', 'error');
    return;
  }

  const saveBtn = document.getElementById('saveBtn');
  saveBtn.disabled = true;
  saveBtn.textContent = '⏳ 保存中...';

  try {
    await request('/word/save', {
      method: 'POST',
      body: JSON.stringify(currentQueryResult),
    });

    showToast('单词保存成功！', 'success');
    // 刷新单词列表
    loadWordList(currentPage);
  } catch (err) {
    showToast(err.message, 'error');
  } finally {
    saveBtn.disabled = false;
    saveBtn.textContent = '💾 保存单词';
  }
}

async function loadWordList(page) {
  const container = document.getElementById('wordListContainer');
  if (!container) return;

  container.innerHTML = '<div class="loading">加载中...</div>';

  try {
    const data = await request(`/words?page=${page}&page_size=${PAGE_SIZE}`);
    currentPage = page;

    if (data.words.length === 0) {
      container.innerHTML = '<div class="word-list-empty">还没有保存单词。搜索并保存你的第一个单词吧！</div>';
    } else {
      const list = document.createElement('ul');
      list.className = 'word-list';

      data.words.forEach((word) => {
        const item = document.createElement('li');
        item.className = 'word-list-item';
        item.innerHTML = `
          <div class="word-info">
            <div class="word-name">${word.word}</div>
            <div class="word-def">${word.definition}</div>
          </div>
          <div style="display:flex;align-items:center;gap:8px;">
            <span class="word-date">${word.created_at}</span>
            <button class="btn btn-danger" data-id="${word.id}">🗑 删除</button>
          </div>
        `;

        // 删除事件
        const deleteBtn = item.querySelector('.btn-danger');
        deleteBtn.addEventListener('click', async () => {
          try {
            await request(`/word/${word.id}`, { method: 'DELETE' });
            showToast('单词已删除', 'success');
            loadWordList(currentPage);
          } catch (err) {
            showToast(err.message, 'error');
          }
        });

        list.appendChild(item);
      });

      container.innerHTML = '';
      container.appendChild(list);
    }

    // 更新分页
    const totalPages = Math.ceil(data.total / PAGE_SIZE) || 1;
    document.getElementById('pageInfo').textContent = `第 ${page} 页，共 ${totalPages} 页`;
    document.getElementById('prevPageBtn').disabled = page <= 1;
    document.getElementById('nextPageBtn').disabled = page >= totalPages;
  } catch (err) {
    container.innerHTML = `<div class="word-list-empty">加载单词失败：${err.message}</div>`;
  }
}

// ============================================================
// 初始化
// ============================================================
function init() {
  const token = localStorage.getItem('token');
  if (token) {
    renderMainPanel();
  } else {
    renderAuthPage();
  }
}

init();
