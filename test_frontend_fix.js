// 测试前端修复后的功能
console.log('=== 前端界面修复测试 ===');

// 测试1: 检查关键函数是否存在
console.log('测试函数定义:');
console.log('- window.login:', typeof window.login);
console.log('- window.register:', typeof window.register);
console.log('- showSection:', typeof showSection);
console.log('- loadStations:', typeof loadStations);

// 测试2: 检查DOM元素
console.log('\n测试DOM元素:');
const elements = [
    'loginSection',
    'querySection', 
    'mySection',
    'orderSection',
    'username',
    'password',
    'fromStation',
    'toStation',
    'travelDate'
];

elements.forEach(id => {
    const el = document.getElementById(id);
    console.log(`${id}: ${el ? '✓ 存在' : '✗ 不存在'}`);
});

// 测试3: 模拟登录
console.log('\n模拟登录测试:');
if (window.login) {
    console.log('login函数可用，可以进行登录测试');
} else {
    console.error('❌ login函数不可用');
}

// 测试4: 检查车站数据加载
console.log('\n检查车站数据:');
const fromStation = document.getElementById('fromStation');
const toStation = document.getElementById('toStation');

if (fromStation && toStation) {
    console.log(`出发站选项数: ${fromStation.options.length}`);
    console.log(`到达站选项数: ${toStation.options.length}`);
    
    if (fromStation.options.length > 1) {
        console.log('✓ 车站数据已加载');
    } else {
        console.log('? 车站数据可能未加载');
    }
}

console.log('\n=== 测试完成 ===');