import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Input } from '../components/ui/input';
import { Plus, Search, Edit, Trash2 } from 'lucide-react';
import { RoomType } from '../types/room';
import { roomService } from '../services/room';
import { propertyService } from '../services/property';
import { Property } from '../types/property';

const RoomTypeList: React.FC = () => {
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
      const mockRoomTypes: RoomType[] = [
        {
          id: '1',
          property_id: '1',
          name: '标准大床房',
          description: '舒适的标准大床房，配备独立卫浴',
          bed_type: '大床',
          bed_count: 1,
          max_guests: 2,
          area: 25,
          base_price: 299,
          amenities: ['WiFi', '空调', '电视', '独立卫浴'],
          created_time: new Date().toISOString(),
        },
        {
          id: '2',
          property_id: '1',
          name: '豪华双床房',
          description: '宽敞的豪华双床房，适合家庭出行',
          bed_type: '双床',
          bed_count: 2,
          max_guests: 4,
          area: 35,
          base_price: 399,
          amenities: ['WiFi', '空调', '电视', '独立卫浴', '小冰箱'],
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
          amenities: ['WiFi', '空调', '电视', '独立卫浴', '办公桌', '小冰箱', '保险箱'],
          created_time: new Date().toISOString(),
        },
      ];

      const propertiesData = await propertyService.getAllProperties();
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

  const getStatusBadge = (status: string) => {
    const statusMap: Record<string, { label: string; className: string }> = {
      active: { label: '启用', className: 'bg-green-100 text-green-800' },
      inactive: { label: '停用', className: 'bg-gray-100 text-gray-800' }
    };

    const statusInfo = statusMap[status] || { label: status, className: 'bg-gray-100 text-gray-800' };

    return (
      <span className={`px-2 py-1 rounded-full text-xs font-medium ${statusInfo.className}`}>
        {statusInfo.label}
      </span>
    );
  };

  const filteredRoomTypes = roomTypes.filter(roomType =>
    roomType.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    roomType.description.toLowerCase().includes(searchTerm.toLowerCase())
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
          <h1 className="text-3xl font-bold">房型管理</h1>
          <p className="text-gray-600 mt-2">管理房源的所有房型信息</p>
        </div>
        <Button className="flex items-center gap-2">
          <Plus className="w-4 h-4" />
          添加房型
        </Button>
      </div>

      <Card className="mb-6">
        <CardContent className="p-4">
          <div className="flex items-center gap-4">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
              <Input
                placeholder="搜索房型名称或描述..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="pl-10"
              />
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-6">
        {filteredRoomTypes.map((roomType) => (
          <Card key={roomType.id}>
            <CardHeader>
              <div className="flex justify-between items-start">
                <div>
                  <CardTitle className="flex items-center gap-2">
                    {roomType.name}
                    {getStatusBadge('active')}
                  </CardTitle>
                  <p className="text-gray-600 mt-1">{roomType.description}</p>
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
                  <span className="text-gray-500">所属房源:</span>
                  <div className="font-medium">{getPropertyName(roomType.property_id)}</div>
                </div>
                <div>
                  <span className="text-gray-500">床型:</span>
                  <div className="font-medium">{roomType.bed_type} × {roomType.bed_count}</div>
                </div>
                <div>
                  <span className="text-gray-500">最大人数:</span>
                  <div className="font-medium">{roomType.max_guests}人</div>
                </div>
                <div>
                  <span className="text-gray-500">面积:</span>
                  <div className="font-medium">{roomType.area}㎡</div>
                </div>
                <div>
                  <span className="text-gray-500">基础价格:</span>
                  <div className="font-medium text-green-600">¥{roomType.base_price}</div>
                </div>
                <div>
                  <span className="text-gray-500">设施:</span>
                  <div className="flex flex-wrap gap-1 mt-1">
                    {Array.isArray(roomType.amenities) && roomType.amenities.map((amenity, index) => (
                      <span key={index} className="px-2 py-1 rounded-full text-xs border border-gray-200 bg-white">
                        {amenity}
                      </span>
                    ))}
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {filteredRoomTypes.length === 0 && (
        <Card>
          <CardContent className="p-8 text-center">
            <div className="text-gray-500">
              {searchTerm ? '没有找到匹配的房型' : '暂无房型数据'}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
};

export default RoomTypeList;