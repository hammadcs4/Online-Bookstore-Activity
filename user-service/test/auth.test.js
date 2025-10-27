const request = require('supertest');
const app = require('../src/server');

jest.mock('../src/db', () => ({
  query: jest.fn()
}));

const db = require('../src/db');

test('signup creates user', async () => {
  // First call checks for existing email -> return empty
  db.query.mockImplementationOnce(() => Promise.resolve([[]]))
    // Second call is insert -> simulate result with insertId
    .mockImplementationOnce(() => Promise.resolve([{ insertId: 123 }]));

  const res = await request(app).post('/api/auth/signup').send({ email: 'a@b.com', password: 'pass' });
  expect(res.statusCode).toBe(201);
  expect(res.body).toHaveProperty('token');
});
