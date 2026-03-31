# Scenario: Fix the Broken Nginx Server
# The nginx config has a typo that prevents it from starting.
# The user must find and fix the config to make nginx serve on port 80.

FROM ubuntu:22.04

RUN apt-get update && \
    apt-get install -y nginx curl vim nano && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

# Break the config: typo in "listen" directive
RUN sed -i 's/listen 80 default_server;/listn 80 default_server;/' /etc/nginx/sites-available/default

# Copy a simple index page
RUN echo '<h1>DevOps Lab - Nginx is working!</h1>' > /var/www/html/index.html

# Keep the container alive with bash
CMD ["/bin/bash"]
