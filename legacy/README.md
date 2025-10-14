<p align="center">
  <img src="images/header.svg" alt="Scrabble Header" />
</p>

## Getting Started

1. Create a `.env` file based on the provided example.
2. Build the Docker image:

   ```sh
   docker build -t schmubble-app .
   ```

3. Run the Docker container:

   ```sh
   docker run -p 3000:<port_from_env> schmubble-app
   ```

   This will start the backend server on port 3000.  
   You can adjust the port mapping as needed.

## Development

1. Run `npm run setup`
2. Run `npm run dev:all`
