import { Property } from './property';

export interface RoomType {
  id: string;
  property_id: string;
  name: string;
  description: string;
  bed_type: string;
  bed_count: number;
  max_guests: number;
  area: number;
  base_price: number;
  amenities: any;
  created_time: string;
  property?: Property;
}

export interface Room {
  id: string;
  property_id: string;
  room_type_id: string;
  room_number: string;
  floor: string;
  status: 'available' | 'booked' | 'occupied' | 'maintenance';
  images: any;
  created_time: string;
  property?: Property;
  room_type?: RoomType;
}

export interface CreateRoomTypeRequest {
  property_id: string;
  name: string;
  description: string;
  bed_type: string;
  bed_count: number;
  max_guests: number;
  area: number;
  base_price: number;
  amenities: any;
}

export interface CreateRoomRequest {
  property_id: string;
  room_type_id: string;
  room_number: string;
  floor: string;
  status?: 'available' | 'booked' | 'occupied' | 'maintenance';
  images: any;
}