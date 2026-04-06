import { readFileSync, writeFileSync, copyFileSync, existsSync, readdirSync, unlinkSync, statSync, mkdirSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';
import { getDb, reconnect } from '../database/db.js';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);

// 获取项目根目录 - 相对于当前文件
const DATA_DIR = join(__dirname, '../../data');
const VERSIONS_DIR = join(DATA_DIR, 'versions');
const DB_FILE = join(DATA_DIR, 'homework.db');
const VERSIONS_INDEX = join(VERSIONS_DIR, 'versions.json');

// 确保版本目录存在
try {
  if (!existsSync(VERSIONS_DIR)) {
    mkdirSync(VERSIONS_DIR, { recursive: true });
    console.log('版本目录创建成功:', VERSIONS_DIR);
  }
} catch (error) {
  console.error('创建版本目录失败:', error);
}

// 初始化版本索引文件
try {
  if (!existsSync(VERSIONS_INDEX)) {
    writeFileSync(VERSIONS_INDEX, JSON.stringify({ versions: [] }, null, 2));
    console.log('版本索引文件初始化成功:', VERSIONS_INDEX);
  }
} catch (error) {
  console.error('初始化版本索引文件失败:', error);
}

/**
 * 创建新版本（数据库快照）
 * @param {Object} metadata - 版本元数据
 * @param {string} metadata.operation - 操作类型：create_course, update_course, delete_course, create_student, update_student, delete_student, toggle_status
 * @param {string} metadata.table - 表名：courses, students
 * @param {number} metadata.record_id - 记录ID
 * @param {string} metadata.record_name - 记录名称（课程名/学生名）
 * @param {string} metadata.user - 操作用户
 * @param {Object} metadata.changes - 变化数据 {before: {}, after: {}}
 * @param {string} metadata.description - 操作描述
 * @returns {Object} 创建的版本信息
 */
export function createVersion(metadata) {
  const timestamp = new Date();
  const timestampStr = timestamp.toISOString().replace(/[:.]/g, '').replace('T', '_').substring(0, 15);
  
  // 生成版本ID
  const versionId = `${timestampStr}_${metadata.operation}_${metadata.record_name || metadata.record_id}`.replace(/[^a-zA-Z0-9_-]/g, '_');
  
  // 版本文件名
  const versionFile = join(VERSIONS_DIR, `${versionId}.db`);
  
  try {
    // 1. 执行WAL checkpoint确保数据写入主文件
    try {
      const currentDb = getDb();
      currentDb.pragma('wal_checkpoint(TRUNCATE)');
      console.log('创建版本前执行WAL checkpoint');
    } catch (error) {
      console.warn('WAL checkpoint执行失败:', error.message);
    }
    
    // 2. 复制数据库文件作为版本快照
    copyFileSync(DB_FILE, versionFile);
    
    // 2. 读取当前版本索引
    const indexContent = readFileSync(VERSIONS_INDEX, 'utf8');
    const index = JSON.parse(indexContent);
    
    // 3. 创建版本记录
    const versionRecord = {
      id: versionId,
      timestamp: timestamp.toISOString(),
      file: `${versionId}.db`,
      size: existsSync(versionFile) ? statSync(versionFile).size : 0,
      ...metadata
    };
    
    // 4. 添加到索引
    index.versions.unshift(versionRecord); // 最新版本在前面
    
    // 5. 限制版本数量（保留最近50个版本）
    if (index.versions.length > 50) {
      const oldVersions = index.versions.slice(50);
      index.versions = index.versions.slice(0, 50);
      
      // 异步删除旧版本文件
      setTimeout(() => {
        for (const oldVersion of oldVersions) {
          try {
            const oldFile = join(VERSIONS_DIR, oldVersion.file);
            if (existsSync(oldFile)) {
              unlinkSync(oldFile);
            }
          } catch (error) {
            console.error(`删除旧版本文件失败: ${oldVersion.file}`, error);
          }
        }
      }, 0);
    }
    
    // 6. 保存索引
    writeFileSync(VERSIONS_INDEX, JSON.stringify(index, null, 2));
    
    console.log(`版本创建成功: ${versionId}`);
    return versionRecord;
    
  } catch (error) {
    console.error('创建版本失败:', error);
    throw error;
  }
}

/**
 * 获取版本列表
 * @param {Object} filters - 筛选条件
 * @param {string} filters.operation - 操作类型筛选
 * @param {string} filters.table - 表名筛选
 * @param {string} filters.user - 用户筛选
 * @param {string} filters.startDate - 开始日期
 * @param {string} filters.endDate - 结束日期
 * @param {number} filters.page - 页码
 * @param {number} filters.pageSize - 每页数量
 * @returns {Object} 版本列表和分页信息
 */
export function getVersions(filters = {}) {
  try {
    const indexContent = readFileSync(VERSIONS_INDEX, 'utf8');
    const index = JSON.parse(indexContent);
    
    let versions = [...index.versions];
    
    // 应用筛选
    if (filters.operation) {
      versions = versions.filter(v => v.operation === filters.operation);
    }
    if (filters.table) {
      versions = versions.filter(v => v.table === filters.table);
    }
    if (filters.user) {
      versions = versions.filter(v => v.user === filters.user);
    }
    if (filters.startDate) {
      const start = new Date(filters.startDate);
      versions = versions.filter(v => new Date(v.timestamp) >= start);
    }
    if (filters.endDate) {
      const end = new Date(filters.endDate);
      end.setHours(23, 59, 59, 999);
      versions = versions.filter(v => new Date(v.timestamp) <= end);
    }
    
    // 分页
    const page = Number(filters.page) || 1;
    const pageSize = Number(filters.pageSize) || 20;
    const total = versions.length;
    const startIndex = (page - 1) * pageSize;
    const endIndex = startIndex + pageSize;
    const paginatedVersions = versions.slice(startIndex, endIndex);
    
    return {
      list: paginatedVersions,
      total,
      page,
      pageSize,
      totalPages: Math.ceil(total / pageSize)
    };
    
  } catch (error) {
    console.error('获取版本列表失败:', error);
    throw error;
  }
}

/**
 * 获取版本详情
 * @param {string} versionId - 版本ID
 * @returns {Object} 版本详情
 */
export function getVersion(versionId) {
  try {
    const indexContent = readFileSync(VERSIONS_INDEX, 'utf8');
    const index = JSON.parse(indexContent);
    
    const version = index.versions.find(v => v.id === versionId);
    if (!version) {
      throw new Error(`版本不存在: ${versionId}`);
    }
    
    return version;
    
  } catch (error) {
    console.error('获取版本详情失败:', error);
    throw error;
  }
}

/**
 * 恢复到指定版本
 * @param {string} versionId - 版本ID
 * @param {string} user - 执行恢复的用户
 * @returns {Object} 恢复操作创建的版本记录
 */
export function restoreVersion(versionId, user) {
  try {
    // 1. 获取版本信息
    const version = getVersion(versionId);
    const versionFile = join(VERSIONS_DIR, version.file);
    
    if (!existsSync(versionFile)) {
      throw new Error(`版本文件不存在: ${version.file}`);
    }
    
    // 2. 创建恢复前的版本（用于回滚）
    const backupMetadata = {
      operation: 'restore_database',
      table: 'all',
      record_id: 0,
      record_name: `恢复到版本${versionId}`,
      user,
      changes: {
        before: { current_state: '当前数据库状态' },
        after: { target_version: versionId }
      },
      description: `恢复到版本: ${versionId} (原操作: ${version.operation} - ${version.record_name})`
    };
    
    const backupVersion = createVersion(backupMetadata);
    
    // 3. 停止当前数据库连接（复制文件前）
    // 首先执行checkpoint将WAL文件内容写入主数据库
    try {
      const currentDb = getDb();
      currentDb.pragma('wal_checkpoint(TRUNCATE)');
      console.log('WAL checkpoint执行成功');
    } catch (error) {
      console.warn('WAL checkpoint执行失败:', error.message);
    }
    
    // 4. 关闭当前连接（通过reconnect函数）
    reconnect(); // 这会关闭旧连接
    
    // 5. 删除WAL文件（如果存在）
    const walFile = DB_FILE + '-wal';
    const shmFile = DB_FILE + '-shm';
    try {
      if (existsSync(walFile)) {
        unlinkSync(walFile);
        console.log('删除WAL文件:', walFile);
      }
      if (existsSync(shmFile)) {
        unlinkSync(shmFile);
        console.log('删除SHM文件:', shmFile);
      }
    } catch (error) {
      console.warn('删除WAL/SHM文件失败:', error.message);
    }
    
    // 6. 复制版本文件到当前数据库
    copyFileSync(versionFile, DB_FILE);
    
    // 7. 重新初始化数据库连接
    reconnect();
    
    console.log(`数据库已恢复到版本: ${versionId}`);
    return {
      restoredVersion: version,
      backupVersion: backupVersion,
      message: '恢复成功'
    };
    
  } catch (error) {
    console.error('恢复版本失败:', error);
    throw error;
  }
}

/**
 * 获取版本统计信息
 * @returns {Object} 统计信息
 */
export function getVersionStats() {
  try {
    const indexContent = readFileSync(VERSIONS_INDEX, 'utf8');
    const index = JSON.parse(indexContent);
    
    const stats = {
      total: index.versions.length,
      byOperation: {},
      byTable: {},
      byUser: {},
      recentActivity: index.versions.slice(0, 5).map(v => ({
        id: v.id,
        timestamp: v.timestamp,
        operation: v.operation,
        record_name: v.record_name,
        user: v.user
      }))
    };
    
    // 统计操作类型
    for (const version of index.versions) {
      stats.byOperation[version.operation] = (stats.byOperation[version.operation] || 0) + 1;
      stats.byTable[version.table] = (stats.byTable[version.table] || 0) + 1;
      stats.byUser[version.user] = (stats.byUser[version.user] || 0) + 1;
    }
    
    return stats;
    
  } catch (error) {
    console.error('获取版本统计失败:', error);
    throw error;
  }
}

/**
 * 清理旧版本
 * @param {number} keepCount - 保留的版本数量
 * @returns {number} 删除的版本数量
 */
export function cleanupOldVersions(keepCount = 30) {
  try {
    const indexContent = readFileSync(VERSIONS_INDEX, 'utf8');
    const index = JSON.parse(indexContent);
    
    if (index.versions.length <= keepCount) {
      return 0;
    }
    
    const versionsToKeep = index.versions.slice(0, keepCount);
    const versionsToDelete = index.versions.slice(keepCount);
    
    // 删除文件
    let deletedCount = 0;
    for (const version of versionsToDelete) {
      try {
        const versionFile = join(VERSIONS_DIR, version.file);
        if (existsSync(versionFile)) {
          unlinkSync(versionFile);
          deletedCount++;
        }
      } catch (error) {
        console.error(`删除版本文件失败: ${version.file}`, error);
      }
    }
    
    // 更新索引
    index.versions = versionsToKeep;
    writeFileSync(VERSIONS_INDEX, JSON.stringify(index, null, 2));
    
    console.log(`清理了 ${deletedCount} 个旧版本`);
    return deletedCount;
    
  } catch (error) {
    console.error('清理旧版本失败:', error);
    throw error;
  }
}
