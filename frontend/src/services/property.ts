import api from './api';
import { ApiResponse } from '../types/api';
import { Property, CreatePropertyRequest, UpdatePropertyRequest } from '../types/property';

export const propertyService = {
  // 获取所有房源
  async getAllProperties(): Promise<Property[]> {
    const response = await api.get<ApiResponse<Property[]>>('/properties');
    return response.data.data;
  },

  // 获取单个房源
  async getProperty(id: string): Promise<Property> {
    const response = await api.get<ApiResponse<Property>>(`/properties/${id}`);
    return response.data.data;
  },

  // 创建房源
  async createProperty(data: CreatePropertyRequest): Promise<Property> {
    const response = await api.post<ApiResponse<Property>>('/properties', data);
    return response.data.data;
  },

  // 更新房源
  async updateProperty(id: string, data: UpdatePropertyRequest): Promise<Property> {
    const response = await api.put<ApiResponse<Property>>(`/properties/${id}`, data);
    return response.data.data;
  },

  // 删除房源
  async deleteProperty(id: string): Promise<void> {
    await api.delete<ApiResponse>(`/properties/${id}`);
  },
};