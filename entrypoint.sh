#!/bin/sh
set -e

cd /usr/src/app
npx prisma migrate deploy
npx prisma db seed
npm start --workspace=@schmubble/backend