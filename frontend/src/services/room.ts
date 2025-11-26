import api from './api';
import { ApiResponse } from '../types/api';
import { RoomType, Room, CreateRoomTypeRequest, CreateRoomRequest } from '../types/room';

export const roomService = {
  // 房型相关
  async getRoomTypesByProperty(propertyId: string): Promise<RoomType[]> {
    const response = await api.get<ApiResponse<RoomType[]>>(`/properties/${propertyId}/room-types`);
    return response.data.data;
  },

  async getRoomType(id: string): Promise<RoomType> {
    const response = await api.get<ApiResponse<RoomType>>(`/room-types/${id}`);
    return response.data.data;
  },

  async createRoomType(data: CreateRoomTypeRequest): Promise<RoomType> {
    const response = await api.post<ApiResponse<RoomType>>('/room-types', data);
    return response.data.data;
  },

  async updateRoomType(id: string, data: Partial<RoomType>): Promise<RoomType> {
    const response = await api.put<ApiResponse<RoomType>>(`/room-types/${id}`, data);
    return response.data.data;
  },

  async deleteRoomType(id: string): Promise<void> {
    await api.delete<ApiResponse>(`/room-types/${id}`);
  },

  // 房间相关
  async getRoomsByProperty(propertyId: string): Promise<Room[]> {
    const response = await api.get<ApiResponse<Room[]>>(`/properties/${propertyId}/rooms`);
    return response.data.data;
  },

  async getRoomsByRoomType(roomTypeId: string): Promise<Room[]> {
    const response = await api.get<ApiResponse<Room[]>>(`/room-types/${roomTypeId}/rooms`);
    return response.data.data;
  },

  async getRoom(id: string): Promise<Room> {
    const response = await api.get<ApiResponse<Room>>(`/rooms/${id}`);
    return response.data.data;
  },

  async createRoom(data: CreateRoomRequest): Promise<Room> {
    const response = await api.post<ApiResponse<Room>>('/rooms', data);
    return response.data.data;
  },

  async updateRoom(id: string, data: Partial<Room>): Promise<Room> {
    const response = await api.put<ApiResponse<Room>>(`/rooms/${id}`, data);
    return response.data.data;
  },

  async updateRoomStatus(id: string, status: Room['status']): Promise<void> {
    await api.patch<ApiResponse>(`/rooms/${id}/status`, { status });
  },

  async deleteRoom(id: string): Promise<void> {
    await api.delete<ApiResponse>(`/rooms/${id}`);
  },
};