import Router from '@koa/router';
import db from '../database/db.js';
import { authenticateToken } from '../middleware/auth.js';
import { success, fail } from '../utils/response.js';
import { createVersion } from '../utils/versioning.js';

const router = new Router();

router.get('/', authenticateToken, async (ctx) => {
  const { keyword = '', className = '', status = '', courseId = '', page = 1, pageSize = 10 } = ctx.query;
  const offset = (Number(page) - 1) * Number(pageSize);

  let where = 'WHERE 1=1';
  const params = [];

  if (keyword) {
    where += ' AND (name LIKE ? OR student_no LIKE ?)';
    params.push(`%${keyword}%`, `%${keyword}%`);
  }
  if (className) {
    where += ' AND class_name = ?';
    params.push(className);
  }
  if (status) {
    where += ' AND status = ?';
    params.push(status);
  }

  let rows = db.prepare(`SELECT * FROM students ${where} ORDER BY created_at DESC`).all(...params);

  if (courseId) {
    rows = rows.filter(s => {
      const ids = JSON.parse(s.course_ids || '[]');
      return ids.includes(Number(courseId));
    });
  }

  const total = rows.length;
  const list = rows.slice(offset, offset + Number(pageSize)).map(s => ({
    ...s,
    course_ids: JSON.parse(s.course_ids || '[]'),
  }));

  success(ctx, { list, total, page: Number(page), pageSize: Number(pageSize) });
});

router.get('/classes', authenticateToken, async (ctx) => {
  const classes = db.prepare("SELECT DISTINCT class_name FROM students WHERE class_name != '' ORDER BY class_name")
    .all()
    .map(r => r.class_name);
  success(ctx, classes);
});

router.get('/:id', authenticateToken, async (ctx) => {
  const student = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  if (!student) {
    return fail(ctx, 404, '学生不存在');
  }
  student.course_ids = JSON.parse(student.course_ids || '[]');

  const courses = db.prepare('SELECT id, name FROM courses').all();
  const enrolledCourses = courses.filter(c => student.course_ids.includes(c.id));

  success(ctx, { ...student, enrolledCourses });
});

router.post('/', authenticateToken, async (ctx) => {
  const { name, student_no, class_name, phone, email, status, course_ids } = ctx.request.body;

  if (!name) {
    return fail(ctx, 400, '学生姓名不能为空');
  }
  if (!student_no) {
    return fail(ctx, 400, '学号不能为空');
  }

  // 检查学号是否已存在
  const existingStudent = db.prepare('SELECT id FROM students WHERE student_no = ?').get(student_no);
  if (existingStudent) {
    return fail(ctx, 400, '学号已存在');
  }

  const courseIdsArray = Array.isArray(course_ids) ? course_ids : [];
  const courseIdsJson = JSON.stringify(courseIdsArray);

  const result = db.prepare(`
    INSERT INTO students (name, student_no, class_name, phone, email, status, course_ids)
    VALUES (?, ?, ?, ?, ?, ?, ?)
  `).run(
    name,
    student_no,
    class_name || '',
    phone || '',
    email || '',
    status || 'active',
    courseIdsJson
  );

  // 更新课程选课计数
  updateCourseCounts();

  const student = db.prepare('SELECT * FROM students WHERE id = ?').get(result.lastInsertRowid);
  student.course_ids = JSON.parse(student.course_ids || '[]');
  
  // 创建版本记录
  try {
    createVersion({
      operation: 'create_student',
      table: 'students',
      record_id: student.id,
      record_name: student.name,
      user: ctx.state.user?.username || 'unknown',
      changes: {
        before: null,
        after: student
      },
      description: `创建新学生: ${student.name} (${student.student_no})`
    });
  } catch (error) {
    console.error('创建版本记录失败:', error);
    // 不阻止主操作，仅记录错误
  }
  
  ctx.status = 201;
  success(ctx, student);
});

router.put('/:id', authenticateToken, async (ctx) => {
  const existing = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  if (!existing) {
    return fail(ctx, 404, '学生不存在');
  }

  const { name, student_no, class_name, phone, email, status, course_ids } = ctx.request.body;

  // 如果提供了新学号，检查是否与其他学生冲突
  if (student_no && student_no !== existing.student_no) {
    const conflictStudent = db.prepare('SELECT id FROM students WHERE student_no = ? AND id != ?').get(student_no, ctx.params.id);
    if (conflictStudent) {
      return fail(ctx, 400, '学号已存在');
    }
  }

  const courseIdsArray = course_ids !== undefined 
    ? (Array.isArray(course_ids) ? course_ids : [])
    : JSON.parse(existing.course_ids || '[]');
  const courseIdsJson = JSON.stringify(courseIdsArray);

  // 检查数据是否实际发生变化
  const existingCourseIds = JSON.parse(existing.course_ids || '[]');
  const hasChanges = 
    (name !== undefined && name !== existing.name) ||
    (student_no !== undefined && student_no !== existing.student_no) ||
    (class_name !== undefined && class_name !== existing.class_name) ||
    (phone !== undefined && phone !== existing.phone) ||
    (email !== undefined && email !== existing.email) ||
    (status !== undefined && status !== existing.status) ||
    (course_ids !== undefined && JSON.stringify(courseIdsArray.sort()) !== JSON.stringify(existingCourseIds.sort()));

  db.prepare(`
    UPDATE students SET 
      name = ?, 
      student_no = ?, 
      class_name = ?, 
      phone = ?, 
      email = ?, 
      status = ?, 
      course_ids = ?,
      updated_at = CURRENT_TIMESTAMP
    WHERE id = ?
  `).run(
    name ?? existing.name,
    student_no ?? existing.student_no,
    class_name ?? existing.class_name,
    phone ?? existing.phone,
    email ?? existing.email,
    status ?? existing.status,
    courseIdsJson,
    ctx.params.id
  );

  // 更新课程选课计数
  updateCourseCounts();

  const student = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  student.course_ids = JSON.parse(student.course_ids || '[]');
  
  // 如果数据有变化，创建版本记录
  if (hasChanges) {
    try {
      createVersion({
        operation: 'update_student',
        table: 'students',
        record_id: student.id,
        record_name: student.name,
        user: ctx.state.user?.username || 'unknown',
        changes: {
          before: { ...existing, course_ids: existingCourseIds },
          after: student
        },
        description: `更新学生信息: ${student.name} (${student.student_no})`
      });
    } catch (error) {
      console.error('创建版本记录失败:', error);
      // 不阻止主操作，仅记录错误
    }
  }
  
  success(ctx, student);
});

router.delete('/:id', authenticateToken, async (ctx) => {
  const existing = db.prepare('SELECT * FROM students WHERE id = ?').get(ctx.params.id);
  if (!existing) {
    return fail(ctx, 404, '学生不存在');
  }

  // 创建版本记录（删除前）
  try {
    const existingCourseIds = JSON.parse(existing.course_ids || '[]');
    createVersion({
      operation: 'delete_student',
      table: 'students',
      record_id: existing.id,
      record_name: existing.name,
      user: ctx.state.user?.username || 'unknown',
      changes: {
        before: { ...existing, course_ids: existingCourseIds },
        after: null
      },
      description: `删除学生: ${existing.name} (${existing.student_no})`
    });
  } catch (error) {
    console.error('创建版本记录失败:', error);
    // 不阻止主操作，仅记录错误
  }

  db.prepare('DELETE FROM students WHERE id = ?').run(ctx.params.id);
  
  // 更新课程选课计数
  updateCourseCounts();
  
  success(ctx, null, '删除成功');
});

function updateCourseCounts() {
  const courses = db.prepare('SELECT id FROM courses').all();
  const students = db.prepare('SELECT course_ids FROM students').all();

  for (const course of courses) {
    const count = students.filter(s => {
      const ids = JSON.parse(s.course_ids || '[]');
      return ids.includes(course.id);
    }).length;
    db.prepare('UPDATE courses SET student_count = ? WHERE id = ?').run(count, course.id);
  }
}

export default router;
