import request from './request'

export interface Course {
  id: number
  name: string
  description: string
  instructor: string
  category: string
  status: string
  student_count: number
  lesson_count: number
  created_at: string
  updated_at: string
}

export interface CourseListResponse {
  list: Course[]
  total: number
  page: number
  pageSize: number
}

export interface CreateCourseRequest {
  name: string
  description?: string
  instructor?: string
  category?: string
  status?: string
  lesson_count?: number
}

export interface UpdateCourseRequest extends Partial<CreateCourseRequest> {}

export const coursesApi = {
  // 获取课程列表
  async getCourses(params: {
    keyword?: string
    status?: string
    category?: string
    page?: number
    pageSize?: number
    sortField?: string
    sortOrder?: string
  }): Promise<CourseListResponse> {
    const response = await request.get<CourseListResponse>('/courses', { params })
    return response.data
  },

  // 获取课程分类
  async getCategories(): Promise<string[]> {
    const response = await request.get<string[]>('/courses/categories')
    return response.data
  },

  // 获取课程详情
  async getCourse(id: number): Promise<Course> {
    const response = await request.get<Course>(`/courses/${id}`)
    return response.data
  },

  // 创建课程
  async createCourse(data: CreateCourseRequest): Promise<Course> {
    const response = await request.post<Course>('/courses', data)
    return response.data
  },

  // 更新课程
  async updateCourse(id: number, data: UpdateCourseRequest): Promise<Course> {
    const response = await request.put<Course>(`/courses/${id}`, data)
    return response.data
  },

  // 删除课程
  async deleteCourse(id: number): Promise<void> {
    await request.delete(`/courses/${id}`)
  },

  // 切换课程状态
  async toggleCourseStatus(id: number): Promise<Course> {
    const response = await request.patch<Course>(`/courses/${id}/status`)
    return response.data
  },
}

export default coursesApi
