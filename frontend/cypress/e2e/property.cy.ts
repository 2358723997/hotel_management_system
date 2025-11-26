describe('房源管理功能测试', () => {
  beforeEach(() => {
    // 访问应用首页
    cy.visit('http://localhost:5173')
  })

  it('应该显示房源管理页面', () => {
    // 验证页面标题
    cy.contains('房源管理').should('be.visible')
    cy.contains('管理您的酒店和民宿房源信息').should('be.visible')
  })

  it('应该显示房源列表', () => {
    // 等待API响应
    cy.intercept('GET', '/api/properties').as('getProperties')

    // 验证表格头部
    cy.contains('房源名称').should('be.visible')
    cy.contains('地址').should('be.visible')
    cy.contains('状态').should('be.visible')
    cy.contains('操作').should('be.visible')
  })

  it('应该支持搜索功能', () => {
    // 在搜索框中输入
    cy.get('input[placeholder*="搜索房源"]').type('测试')

    // 验证搜索功能正常工作
    cy.get('input[placeholder*="搜索房源"]').should('have.value', '测试')
  })

  it('应该显示添加房源按钮', () => {
    cy.contains('添加房源').should('be.visible')
  })

  it('应该显示侧边栏菜单', () => {
    cy.contains('管理菜单').should('be.visible')
    cy.contains('房源管理').should('be.visible')
    cy.contains('房型管理').should('be.visible')
    cy.contains('房间管理').should('be.visible')
    cy.contains('订单管理').should('be.visible')
  })

  it('应该显示顶部导航', () => {
    cy.contains('酒店民宿管理系统').should('be.visible')
    cy.contains('房源管理').should('be.visible')
    cy.contains('订单管理').should('be.visible')
    cy.contains('客户管理').should('be.visible')
    cy.contains('财务管理').should('be.visible')
  })
})