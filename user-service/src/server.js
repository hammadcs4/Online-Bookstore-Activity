const express = require('express');
require('dotenv').config();
const authRoutes = require('./routes/auth');

const app = express();
app.use(express.json());

app.get('/health', (req, res) => res.json({ status: 'ok' }));
app.use('/api/auth', authRoutes);

if (require.main === module) {
  const port = process.env.PORT || 3000;
  app.listen(port, () => console.log(`User service listening on ${port}`));
}

module.exports = app;
