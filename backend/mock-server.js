const express = require('express');
const cors = require('cors');
const { v4: uuidv4 } = require('uuid');

const app = express();
const PORT = 8080;

// 中间件
app.use(cors());
app.use(express.json());

// 模拟数据
let mockProperties = [
  {
    id: '1',
    name: '示例酒店',
    address: '北京市朝阳区示例街道123号',
    phone: '13800138000',
    description: '这是一个示例酒店',
    status: 'active',
    created_time: new Date().toISOString(),
    updated_time: new Date().toISOString()
  }
];

// 统一响应格式
const createResponse = (success, data, message, code = 200) => ({
  success,
  data,
  message,
  code
});

// 健康检查
app.get('/health', (req, res) => {
  res.json({
    status: 'OK',
    message: 'Hotel Management Mock Server is running',
    time: new Date().toISOString()
  });
});

// 获取所有房源
app.get('/api/properties', (req, res) => {
  res.json(createResponse(true, mockProperties, 'Properties retrieved successfully'));
});

// 获取单个房源
app.get('/api/properties/:id', (req, res) => {
  const property = mockProperties.find(p => p.id === req.params.id);
  if (!property) {
    return res.status(404).json(createResponse(false, null, 'Property not found', 404));
  }
  res.json(createResponse(true, property, 'Property retrieved successfully'));
});

// 创建房源
app.post('/api/properties', (req, res) => {
  const { name, address, phone, description, status = 'active' } = req.body;

  if (!name) {
    return res.status(400).json(createResponse(false, null, 'Property name is required', 400));
  }

  const newProperty = {
    id: uuidv4(),
    name,
    address: address || '',
    phone: phone || '',
    description: description || '',
    status,
    created_time: new Date().toISOString(),
    updated_time: new Date().toISOString()
  };

  mockProperties.push(newProperty);

  res.status(201).json(createResponse(true, newProperty, 'Property created successfully', 201));
});

// 更新房源
app.put('/api/properties/:id', (req, res) => {
  const { name, address, phone, description, status } = req.body;
  const propertyIndex = mockProperties.findIndex(p => p.id === req.params.id);

  if (propertyIndex === -1) {
    return res.status(404).json(createResponse(false, null, 'Property not found', 404));
  }

  if (!name) {
    return res.status(400).json(createResponse(false, null, 'Property name is required', 400));
  }

  mockProperties[propertyIndex] = {
    ...mockProperties[propertyIndex],
    name,
    address: address || '',
    phone: phone || '',
    description: description || '',
    status: status || mockProperties[propertyIndex].status,
    updated_time: new Date().toISOString()
  };

  res.json(createResponse(true, mockProperties[propertyIndex], 'Property updated successfully'));
});

// 删除房源
app.delete('/api/properties/:id', (req, res) => {
  const propertyIndex = mockProperties.findIndex(p => p.id === req.params.id);

  if (propertyIndex === -1) {
    return res.status(404).json(createResponse(false, null, 'Property not found', 404));
  }

  mockProperties.splice(propertyIndex, 1);

  res.json(createResponse(true, null, 'Property deleted successfully'));
});

// 房型管理路由 (返回空数据)
app.get('/api/room-types', (req, res) => {
  res.json(createResponse(true, [], 'Room types retrieved successfully'));
});

// 房间管理路由 (返回空数据)
app.get('/api/rooms', (req, res) => {
  res.json(createResponse(true, [], 'Rooms retrieved successfully'));
});

// 启动服务器
app.listen(PORT, () => {
  console.log(`Mock server running on http://localhost:${PORT}`);
  console.log('Health check: http://localhost:8080/health');
  console.log('Properties API: http://localhost:8080/api/properties');
});