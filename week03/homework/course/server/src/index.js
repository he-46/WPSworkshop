import Koa from 'koa';
import Router from '@koa/router';
import cors from '@koa/cors';
import bodyParser from 'koa-bodyparser';
import serve from 'koa-static';
import { fileURLToPath } from 'url';
import { dirname, join } from 'path';
import { readFileSync, existsSync } from 'fs';
import { initDatabase } from './database/init.js';
import authRoutes from './routes/auth.js';
import dashboardRoutes from './routes/dashboard.js';
import courseRoutes from './routes/courses.js';
import studentRoutes from './routes/students.js';
import summaryRoutes from './routes/summary.js';
import staticRoutes from './routes/static.js';
import versionRoutes from './routes/versions.js';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);

const app = new Koa();
const router = new Router();

initDatabase();

app.use(cors({ credentials: true }));
app.use(bodyParser());

app.use(async (ctx, next) => {
  try {
    await next();
  } catch (err) {
    const status = err.status || 500;
    ctx.status = status;
    ctx.body = { code: status, msg: err.message || '服务器内部错误', data: null };
    console.error(`[${new Date().toISOString()}] ${err.message}`);
  }
});

// API路由
router.use('/api/auth', authRoutes.routes());
router.use('/api/dashboard', dashboardRoutes.routes());
router.use('/api/courses', courseRoutes.routes());
router.use('/api/students', studentRoutes.routes());
router.use('/api/summary', summaryRoutes.routes());
router.use('/api/static', staticRoutes.routes());
router.use('/api/versions', versionRoutes.routes());

app.use(router.routes());
app.use(router.allowedMethods());

// 静态资源托管 - 前端构建产物
const clientDistPath = join(__dirname, '../../client/dist');
console.log(`静态资源路径: ${clientDistPath}`);
console.log(`路径是否存在: ${existsSync(clientDistPath)}`);

app.use(serve(clientDistPath, { index: 'index.html' }));

// SPA路由 - 所有其他路由返回index.html
app.use(async (ctx, next) => {
  if (ctx.path.startsWith('/api/')) {
    return await next();
  }
  
  try {
    const indexPath = join(clientDistPath, 'index.html');
    console.log(`请求路径: ${ctx.path}, 返回index.html`);
    ctx.type = 'html';
    ctx.body = readFileSync(indexPath);
  } catch (error) {
    console.error(`SPA路由错误: ${error.message}`);
    ctx.status = 404;
    ctx.body = '页面未找到';
  }
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  console.log(`服务端已启动: http://localhost:${PORT}`);
  console.log(`前端静态资源托管在: ${clientDistPath}`);
});
