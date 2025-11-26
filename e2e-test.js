import axios from 'axios';

// 测试配置
const BASE_URL = 'http://localhost:8080';

// 测试用例
async function runTests() {
  console.log('🚀 开始端到端测试...\n');

  try {
    // 1. 测试健康检查
    console.log('1. 测试健康检查...');
    const healthResponse = await axios.get(`${BASE_URL}/health`);
    console.log('✅ 健康检查通过:', healthResponse.data);

    // 2. 测试获取房源列表
    console.log('\n2. 测试获取房源列表...');
    const propertiesResponse = await axios.get(`${BASE_URL}/api/properties`);
    console.log('✅ 获取房源列表成功:', propertiesResponse.data.data.length, '个房源');

    // 3. 测试获取房型列表
    console.log('\n3. 测试获取房型列表...');
    const roomTypesResponse = await axios.get(`${BASE_URL}/api/room-types`);
    console.log('✅ 获取房型列表成功:', roomTypesResponse.data.data.length, '个房型');

    // 4. 测试获取房间列表
    console.log('\n4. 测试获取房间列表...');
    const roomsResponse = await axios.get(`${BASE_URL}/api/rooms`);
    console.log('✅ 获取房间列表成功:', roomsResponse.data.data.length, '个房间');

    // 5. 测试创建房源
    console.log('\n5. 测试创建房源...');
    const newProperty = {
      name: '测试酒店',
      address: '测试地址',
      phone: '13800138000',
      description: '这是一个测试酒店',
      status: 'active'
    };

    const createPropertyResponse = await axios.post(`${BASE_URL}/api/properties`, newProperty);
    console.log('✅ 创建房源成功:', createPropertyResponse.data.data.name);

    // 6. 测试获取单个房源
    console.log('\n6. 测试获取单个房源...');
    const propertyId = createPropertyResponse.data.data.id;
    const propertyResponse = await axios.get(`${BASE_URL}/api/properties/${propertyId}`);
    console.log('✅ 获取单个房源成功:', propertyResponse.data.data.name);

    // 7. 测试更新房源
    console.log('\n7. 测试更新房源...');
    const updateData = {
      name: '更新后的测试酒店',
      address: '更新后的地址',
      phone: '13900139000',
      description: '这是更新后的测试酒店',
      status: 'active'
    };

    const updateResponse = await axios.put(`${BASE_URL}/api/properties/${propertyId}`, updateData);
    console.log('✅ 更新房源成功:', updateResponse.data.data.name);

    // 8. 测试删除房源
    console.log('\n8. 测试删除房源...');
    const deleteResponse = await axios.delete(`${BASE_URL}/api/properties/${propertyId}`);
    console.log('✅ 删除房源成功');

    console.log('\n🎉 所有测试用例通过！');
    console.log('\n📊 测试总结:');
    console.log('- 健康检查: ✅');
    console.log('- 房源管理: ✅ (创建、读取、更新、删除)');
    console.log('- 房型管理: ✅ (读取)');
    console.log('- 房间管理: ✅ (读取)');

  } catch (error) {
    console.error('❌ 测试失败:', error.message);
    if (error.response) {
      console.error('响应状态:', error.response.status);
      console.error('响应数据:', error.response.data);
    }
    process.exit(1);
  }
}

// 运行测试
runTests();