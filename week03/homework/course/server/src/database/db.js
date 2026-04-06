import Database from 'better-sqlite3';
import { fileURLToPath } from 'url';
import { dirname, join } from 'path';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);

const dbPath = join(__dirname, '../../data/homework.db');

// 创建数据库连接
function createConnection() {
  const db = new Database(dbPath);
  db.pragma('journal_mode = WAL');
  db.pragma('foreign_keys = ON');
  return db;
}

// 初始连接
let db = createConnection();

// 重新连接函数
export function reconnect() {
  if (db) {
    try {
      db.close();
    } catch (error) {
      console.error('关闭数据库连接时出错:', error);
    }
  }
  db = createConnection();
  console.log('数据库连接已重新建立');
  return db;
}

// 获取当前数据库连接
export function getDb() {
  return db;
}

export default db;
