import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Input } from '../components/ui/input';
import { Plus, Search, Edit, Trash2, Home } from 'lucide-react';
import { Room, RoomType } from '../types/room';
import { roomService } from '../services/room';
import { propertyService } from '../services/property';
import { Property } from '../types/property';

const RoomList: React.FC = () => {
  const [rooms, setRooms] = useState<Room[]>([]);
  const [roomTypes, setRoomTypes] = useState<RoomType[]>([]);
  const [properties, setProperties] = useState<Property[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      setLoading(true);
      // 由于当前API返回空数据，这里使用模拟数据
      const mockRooms: Room[] = [
        {
          id: '1',
          property_id: '1',
          room_type_id: '1',
          room_number: '101',
          floor: '1',
          status: 'available',
          images: [],
          created_time: new Date().toISOString(),
        },
        {
          id: '2',
          property_id: '1',
          room_type_id: '1',
          room_number: '102',
          floor: '1',
          status: 'occupied',
          images: [],
          created_time: new Date().toISOString(),
        },
        {
          id: '3',
          property_id: '1',
          room_type_id: '2',
          room_number: '201',
          floor: '2',
          status: 'available',
          images: [],
          created_time: new Date().toISOString(),
        },
        {
          id: '4',
          property_id: '1',
          room_type_id: '2',
          room_number: '202',
          floor: '2',
          status: 'maintenance',
          images: [],
          created_time: new Date().toISOString(),
        },
        {
          id: '5',
          property_id: '1',
          room_type_id: '3',
          room_number: '301',
          floor: '3',
          status: 'booked',
          images: [],
          created_time: new Date().toISOString(),
        },
      ];

      const mockRoomTypes: RoomType[] = [
        {
          id: '1',
          property_id: '1',
          name: '标准大床房',
          description: '舒适的标准大床房',
          bed_type: '大床',
          bed_count: 1,
          max_guests: 2,
          area: 25,
          base_price: 299,
          amenities: [],
          created_time: new Date().toISOString(),
        },
        {
          id: '2',
          property_id: '1',
          name: '豪华双床房',
          description: '宽敞的豪华双床房',
          bed_type: '双床',
          bed_count: 2,
          max_guests: 4,
          area: 35,
          base_price: 399,
          amenities: [],
          created_time: new Date().toISOString(),
        },
        {
          id: '3',
          property_id: '1',
          name: '商务套房',
          description: '配备办公区域的商务套房',
          bed_type: '大床',
          bed_count: 1,
          max_guests: 2,
          area: 45,
          base_price: 599,
          amenities: [],
          created_time: new Date().toISOString(),
        },
      ];

      const propertiesData = await propertyService.getAllProperties();
      setRooms(mockRooms);
      setRoomTypes(mockRoomTypes);
      setProperties(propertiesData);
    } catch (error) {
      console.error('加载数据失败:', error);
    } finally {
      setLoading(false);
    }
  };

  const getPropertyName = (propertyId: string) => {
    const property = properties.find(p => p.id === propertyId);
    return property ? property.name : '未知房源';
  };

  const getRoomTypeName = (roomTypeId: string) => {
    const roomType = roomTypes.find(rt => rt.id === roomTypeId);
    return roomType ? roomType.name : '未知房型';
  };

  const getStatusBadge = (status: Room['status']) => {
    const statusMap: Record<string, { label: string; className: string }> = {
      available: { label: '可预订', className: 'bg-green-100 text-green-800' },
      booked: { label: '已预订', className: 'bg-blue-100 text-blue-800' },
      occupied: { label: '已入住', className: 'bg-orange-100 text-orange-800' },
      maintenance: { label: '维护中', className: 'bg-red-100 text-red-800' }
    };

    const statusInfo = statusMap[status] || { label: status, className: 'bg-gray-100 text-gray-800' };

    return (
      <span className={`px-2 py-1 rounded-full text-xs font-medium ${statusInfo.className}`}>
        {statusInfo.label}
      </span>
    );
  };

  const filteredRooms = rooms.filter(room =>
    room.room_number.toLowerCase().includes(searchTerm.toLowerCase()) ||
    getRoomTypeName(room.room_type_id).toLowerCase().includes(searchTerm.toLowerCase())
  );

  if (loading) {
    return (
      <div className="container mx-auto p-6">
        <div className="flex items-center justify-center h-64">
          <div className="text-lg">加载中...</div>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto p-6">
      <div className="flex justify-between items-center mb-6">
        <div>
          <h1 className="text-3xl font-bold">房间管理</h1>
          <p className="text-gray-600 mt-2">管理房源的所有房间信息</p>
        </div>
        <Button className="flex items-center gap-2">
          <Plus className="w-4 h-4" />
          添加房间
        </Button>
      </div>

      <Card className="mb-6">
        <CardContent className="p-4">
          <div className="flex items-center gap-4">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
              <Input
                placeholder="搜索房间号或房型..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="pl-10"
              />
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4">
        {filteredRooms.map((room) => (
          <Card key={room.id}>
            <CardHeader>
              <div className="flex justify-between items-start">
                <div>
                  <CardTitle className="flex items-center gap-2">
                    <Home className="w-5 h-5 text-gray-400" />
                    {room.room_number} 房间
                    {getStatusBadge(room.status)}
                  </CardTitle>
                  <p className="text-gray-600 mt-1">
                    {getPropertyName(room.property_id)} - {getRoomTypeName(room.room_type_id)}
                  </p>
                </div>
                <div className="flex gap-2">
                  <Button variant="outline" size="sm">
                    <Edit className="w-4 h-4" />
                  </Button>
                  <Button variant="outline" size="sm">
                    <Trash2 className="w-4 h-4" />
                  </Button>
                </div>
              </div>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
                <div>
                  <span className="text-gray-500">楼层:</span>
                  <div className="font-medium">{room.floor}楼</div>
                </div>
                <div>
                  <span className="text-gray-500">房型:</span>
                  <div className="font-medium">{getRoomTypeName(room.room_type_id)}</div>
                </div>
                <div>
                  <span className="text-gray-500">房源:</span>
                  <div className="font-medium">{getPropertyName(room.property_id)}</div>
                </div>
                <div>
                  <span className="text-gray-500">状态:</span>
                  <div className="font-medium">{getStatusBadge(room.status)}</div>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {filteredRooms.length === 0 && (
        <Card>
          <CardContent className="p-8 text-center">
            <div className="text-gray-500">
              {searchTerm ? '没有找到匹配的房间' : '暂无房间数据'}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
};

export default RoomList;