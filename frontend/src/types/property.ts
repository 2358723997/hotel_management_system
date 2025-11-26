export interface Property {
  id: string;
  name: string;
  address: string;
  phone: string;
  description: string;
  status: 'active' | 'inactive';
  created_time: string;
  updated_time: string;
}

export interface CreatePropertyRequest {
  name: string;
  address: string;
  phone: string;
  description: string;
  status?: 'active' | 'inactive';
}

export interface UpdatePropertyRequest {
  name: string;
  address: string;
  phone: string;
  description: string;
  status: 'active' | 'inactive';
}