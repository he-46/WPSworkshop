// 对话历史（发给模型用的格式）
let messagesHistory = [
  { role: "system", content: "你是灵犀，一个聪明、有帮助、幽默的AI助手。用中文回复，除非用户明确要求其他语言。" }
];

async function sendMessage(prompt, imageBase64 = null) {
    if (!prompt.trim()) return;

    // 强制显示聊天界面（加这几行）
    welcome.classList.add("hidden");
    chat.classList.remove("hidden");

    // 下面是原有代码...
    addMessage("user", prompt);
    // ...
}
// 用来判断是否已经显示过欢迎页（可选，但推荐保留）
let hasShownChat = false;
// ========== 配置 ==========

const API_BASE = "https://dashscope.aliyuncs.com/compatible-mode/v1";
const MODEL_TEXT = "qwen-plus";          // 纯文本用这个
const MODEL_VISION = "qwen-vl-plus";     // 视觉用这个（或 qwen3-vl-plus 等最新版）

const API_KEY = localStorage.getItem("LINGXI_API_KEY");
if (!API_KEY) {
  const key = prompt("请输入你的阿里云百炼 API Key（LINGXI_API_KEY）：\n（仅本地保存，不会上传）");
  if (key) {
    localStorage.setItem("LINGXI_API_KEY", key);
    location.reload();
  } else {
    alert("需要 API Key 才能使用对话功能");
  }
}

// ========== DOM ==========
const welcome = document.getElementById("welcome");
const chat = document.getElementById("chat");
const messages = document.getElementById("messages");
const input = document.getElementById("input");
const sendBtn = document.getElementById("send");
const imageUpload = document.getElementById("imageUpload");
const clearBtn = document.getElementById("clear");
const toggleThemeBtn = document.getElementById("toggleTheme");

// 主题
let theme = localStorage.getItem("theme") || "light";
document.documentElement.setAttribute("data-theme", theme);
toggleThemeBtn.textContent = theme === "dark" ? "浅色模式" : "深色模式";

toggleThemeBtn.onclick = () => {
  theme = theme === "light" ? "dark" : "light";
  document.documentElement.setAttribute("data-theme", theme);
  localStorage.setItem("theme", theme);
  toggleThemeBtn.textContent = theme === "dark" ? "浅色模式" : "深色模式";
};

// ========== 状态 ==========
let abortController = null;
let currentAiMessage = null;

// ========== 工具函数 ==========
function addMessage(role, content = "", isImage = false) {
  const div = document.createElement("div");
  div.className = `message ${role}`;
  
  if (role === "user" && isImage) {
    const img = document.createElement("img");
    img.src = content;
    img.style.maxWidth = "240px";
    img.style.borderRadius = "12px";
    div.appendChild(img);
  } else if (role === "ai") {
    const rendered = document.createElement("div");
    rendered.innerHTML = marked.parse(content || ""); // 先占位
    div.appendChild(rendered);
    currentAiMessage = rendered;
    hljs.highlightAll(); // 高亮
    addCopyButtons(rendered);
  } else {
    div.textContent = content;
  }

  messages.appendChild(div);
  div.scrollIntoView({ behavior: "smooth" });
  return div;
}

function addCopyButtons(container) {
  container.querySelectorAll("pre").forEach(pre => {
    if (pre.querySelector(".copy-btn")) return;
    const btn = document.createElement("button");
    btn.className = "copy-btn";
    btn.textContent = "复制";
    btn.onclick = () => {
      navigator.clipboard.writeText(pre.textContent).then(() => {
        btn.textContent = "已复制！";
        setTimeout(() => btn.textContent = "复制", 2000);
      });
    };
    pre.appendChild(btn);
  });
}

function scrollToBottom() {
  messages.lastElementChild?.scrollIntoView({ behavior: "smooth" });
}

function showChat() {
  welcome.classList.add("hidden");
  chat.classList.remove("hidden");
}

// ========== 发送逻辑 ==========
async function sendMessage(prompt, imageBase64 = null) {
  if (!prompt.trim()) return;

  // 第一次进入对话，隐藏欢迎页
  if (!hasShownChat) {
    showChat();
    hasShownChat = true;
  }

  // 显示用户消息
  addMessage("user", prompt);
  if (imageBase64) {
    addMessage("user", imageBase64, true);  // 显示图片
  }

  // 清空输入框，禁用发送按钮
  input.value = "";
  sendBtn.disabled = true;

  // 创建 AI 消息占位
  const aiDiv = addMessage("ai", "思考中...");

  abortController = new AbortController();

  // 决定用哪个模型
  const model = imageBase64 ? MODEL_VISION : MODEL_TEXT;

  // 准备本次要发送给 API 的完整 messages
  let currentUserContent = prompt;
  if (imageBase64) {
    currentUserContent = [
      { type: "text", text: prompt || "请描述这张图片的内容" },
      { type: "image_url", image_url: { url: imageBase64 } }
    ];
  }

  // 把当前用户输入加到历史里
  messagesHistory.push({ role: "user", content: currentUserContent });

  try {
    const res = await fetch(`${API_BASE}/chat/completions`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Authorization": `Bearer ${API_KEY}`
      },
      body: JSON.stringify({
        model,
        messages: messagesHistory,          // ← 关键：发完整历史
        stream: true,
        temperature: 0.7
      }),
      signal: abortController.signal
    });

    if (!res.ok) {
      throw new Error(`API 错误: ${res.status} ${await res.text()}`);
    }

    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let fullText = "";

    while (true) {
      const { done, value } = await reader.read();
      if (done) break;

      const chunk = decoder.decode(value);
      const lines = chunk.split("\n");

      for (const line of lines) {
        if (line.startsWith("data: ")) {
          const data = line.slice(6);
          if (data === "[DONE]") continue;
          try {
            const parsed = JSON.parse(data);
            const delta = parsed.choices?.[0]?.delta?.content;
            if (delta) {
              fullText += delta;
              aiDiv.innerHTML = marked.parse(fullText);
              hljs.highlightAll();
              addCopyButtons(aiDiv);
              scrollToBottom();
            }
          } catch (e) {}
        }
      }
    }

    // 流式结束后，把 AI 的完整回复加到历史里
    if (fullText) {
      messagesHistory.push({ role: "assistant", content: fullText });
    }

  } catch (err) {
    if (err.name !== "AbortError") {
      aiDiv.textContent = "出错了：" + (err.message || "未知错误");
    }
  } finally {
    abortController = null;
  }
}

// ========== 事件绑定 ==========
input.oninput = () => {
  sendBtn.disabled = !input.value.trim();
  input.style.height = "auto";
  input.style.height = input.scrollHeight + "px";
};

input.onkeydown = e => {
  if (e.key === "Enter" && !e.shiftKey) {
    e.preventDefault();
    if (!sendBtn.disabled) sendMessage(input.value);
  }
};

sendBtn.onclick = () => sendMessage(input.value);

imageUpload.onchange = async e => {
  const file = e.target.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = ev => {
    const base64 = ev.target.result; // data:image/...;base64,xxxx
    sendMessage(input.value || "请描述这张图片", base64);
    input.value = "";
  };
  reader.readAsDataURL(file);
};

clearBtn.onclick = () => {
    messages.innerHTML = "";
    
    // 重置对话历史（如果你有这个变量）
    messagesHistory = [{
        role: "system",
        content: "你是灵犀，一个聪明、有帮助、幽默的AI助手。用中文回复。"
    }];
    
    // 回到欢迎页
    welcome.classList.remove("hidden");
    chat.classList.add("hidden");
    
    // ──────── 关键：重置输入区状态 ────────
    input.value = "";                   // 清空输入内容
    sendBtn.disabled = true;            // 确保发送按钮禁用（因为没内容）
    input.focus();                      // 让光标回到输入框（可选，但体验更好）
    hasShownChat = false;
    // 如果你有高度自适应代码，也重置一下
    input.style.height = "auto";
    
    // 如果有 abortController，正在生成中也要中止
    if (abortController) {
        abortController.abort();
        abortController = null;
    }
};

// 停止生成（可加个停止按钮，这里简化用清空代替，实际可加按钮控制 abortController.abort()）

// 点击卡片
document.querySelectorAll(".card").forEach(card => {
  card.onclick = () => {
    const prompt = card.dataset.prompt;
    sendMessage(prompt);
  };
});

document.querySelectorAll(".card1").forEach(card => {
  card.onclick = () => {
    const prompt = card.dataset.prompt;
    sendMessage(prompt);
  };
});

document.querySelectorAll(".card2").forEach(card => {
  card.onclick = () => {
    const prompt = card.dataset.prompt;
    sendMessage(prompt);
  };
});

document.querySelectorAll(".card3").forEach(card => {
  card.onclick = () => {
    const prompt = card.dataset.prompt;
    sendMessage(prompt);
  };
});

// 初始化
input.focus();