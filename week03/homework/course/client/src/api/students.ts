import request from './request'

export interface Student {
  id: number
  name: string
  student_no: string
  class_name: string
  phone: string
  email: string
  status: string
  course_ids: number[]
  created_at: string
  updated_at: string
}

export interface StudentListResponse {
  list: Student[]
  total: number
  page: number
  pageSize: number
}

export interface CreateStudentRequest {
  name: string
  student_no: string
  class_name?: string
  phone?: string
  email?: string
  status?: string
  course_ids?: number[]
}

export interface UpdateStudentRequest extends Partial<CreateStudentRequest> {}

export const studentsApi = {
  // 获取学生列表
  async getStudents(params: {
    keyword?: string
    className?: string
    status?: string
    courseId?: string
    page?: number
    pageSize?: number
  }): Promise<StudentListResponse> {
    const response = await request.get<StudentListResponse>('/students', { params })
    return response.data
  },

  // 获取班级列表
  async getClasses(): Promise<string[]> {
    const response = await request.get<string[]>('/students/classes')
    return response.data
  },

  // 获取学生详情
  async getStudent(id: number): Promise<Student & { enrolledCourses: Array<{ id: number; name: string }> }> {
    const response = await request.get<Student & { enrolledCourses: Array<{ id: number; name: string }> }>(`/students/${id}`)
    return response.data
  },

  // 创建学生
  async createStudent(data: CreateStudentRequest): Promise<Student> {
    const response = await request.post<Student>('/students', data)
    return response.data
  },

  // 更新学生
  async updateStudent(id: number, data: UpdateStudentRequest): Promise<Student> {
    const response = await request.put<Student>(`/students/${id}`, data)
    return response.data
  },

  // 删除学生
  async deleteStudent(id: number): Promise<void> {
    await request.delete(`/students/${id}`)
  },
}

export default studentsApi
