#!/bin/bash

# Directory to store certificates
DIR="$(pwd)/certs"
mkdir -p $DIR

# Certificate file names
CA_KEY="$DIR/ca-key.pem"
CA_CERT="$DIR/ca-cert.pem"
SERVER_KEY="$DIR/server-key.pem"
SERVER_CERT="$DIR/server-cert.pem"
CLIENT_KEY="$DIR/client-key.pem"
CLIENT_CERT="$DIR/client-cert.pem"
SERVER_CSR="$DIR/server.csr"
CLIENT_CSR="$DIR/client.csr"
CA_SERIAL="$DIR/ca-serial.srl"

# Step 1: Generate the Certificate Authority (CA)
echo "Step 1: Generating the Certificate Authority (CA)..."
openssl genpkey -algorithm RSA -out $CA_KEY -aes256 -pkeyopt rsa_keygen_bits:4096
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate the CA private key."
    exit 1
fi

openssl req -x509 -new -key $CA_KEY -out $CA_CERT -days 3650 -subj "/CN=my-ca"
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate the CA certificate."
    exit 1
fi
echo "CA generated successfully: $CA_CERT"

# Step 2: Generate the server's private key and certificate signing request (CSR)
echo "Step 2: Generating server's private key and CSR..."
openssl genpkey -algorithm RSA -out $SERVER_KEY -pkeyopt rsa_keygen_bits:4096
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate the server private key."
    exit 1
fi

openssl req -new -key $SERVER_KEY -out $SERVER_CSR -subj "/CN=localhost"
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate the server CSR."
    exit 1
fi
echo "Server CSR generated successfully: $SERVER_CSR"

# Step 3: Sign the server's CSR with the CA certificate
echo "Step 3: Signing the server's CSR with the CA..."
openssl x509 -req -in $SERVER_CSR -CA $CA_CERT -CAkey $CA_KEY -CAcreateserial -out $SERVER_CERT -days 3650
if [ $? -ne 0 ]; then
    echo "Error: Failed to sign the server's CSR with the CA."
    exit 1
fi
echo "Server certificate generated successfully: $SERVER_CERT"

# Step 4: Generate the client's private key and certificate signing request (CSR)
echo "Step 4: Generating client's private key and CSR..."
openssl genpkey -algorithm RSA -out $CLIENT_KEY -pkeyopt rsa_keygen_bits:4096
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate the client private key."
    exit 1
fi

openssl req -new -key $CLIENT_KEY -out $CLIENT_CSR -subj "/CN=client"
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate the client CSR."
    exit 1
fi
echo "Client CSR generated successfully: $CLIENT_CSR"

# Step 5: Sign the client's CSR with the CA certificate
echo "Step 5: Signing the client's CSR with the CA..."
openssl x509 -req -in $CLIENT_CSR -CA $CA_CERT -CAkey $CA_KEY -CAcreateserial -out $CLIENT_CERT -days 3650
if [ $? -ne 0 ]; then
    echo "Error: Failed to sign the client's CSR with the CA."
    exit 1
fi
echo "Client certificate generated successfully: $CLIENT_CERT"

# Step 6: Clean up the CSR files as they are no longer needed


# Final output
echo "Certificate generation complete. Files stored in $DIR:"
echo "CA Certificate: $CA_CERT"
echo "CA Key: $CA_KEY"
echo "Server Certificate: $SERVER_CERT"
echo "Server Key: $SERVER_KEY"
echo "Client Certificate: $CLIENT_CERT"
echo "Client Key: $CLIENT_KEY"

# Display verification commands
echo "To verify the certificates, run the following commands:"
echo "openssl verify -CAfile $CA_CERT $SERVER_CERT"
echo "openssl verify -CAfile $CA_CERT $CLIENT_CERT"
