import json
import time
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from bs4 import BeautifulSoup

def scrape_neetcode_problems():
    """
    Scrape LeetCode problems from NeetCode.io practice page
    Returns a dictionary grouped by topics with lists of problems
    """
    
    # Setup Chrome driver (you can also use Firefox or other browsers)
    # Make sure you have ChromeDriver installed and in PATH
    options = webdriver.ChromeOptions()
    options.add_argument('--headless')  # Run in background
    options.add_argument('--no-sandbox')
    options.add_argument('--disable-dev-shm-usage')
    
    driver = webdriver.Chrome(options=options)
    
    try:
        # Navigate to the page
        url = "https://neetcode.io/practice?tab=neetcode150"
        print(f"Loading {url}...")
        driver.get(url)
        
        # Wait for the page to load (wait for app-table elements)
        wait = WebDriverWait(driver, 10)
        wait.until(EC.presence_of_element_located((By.TAG_NAME, "app-table")))
        
        # Give it a bit more time for all content to load
        time.sleep(3)
        
        # Get the page source and parse with BeautifulSoup
        soup = BeautifulSoup(driver.page_source, 'html.parser')
        
        # paras = soup.find_all('p')
        # print(paras)
        # return
        # Find all app-table elements
        app_tables = soup.find_all('app-table')
        print(f"Found {len(app_tables)} app-table elements")
        
        problems_by_topic = {}
        all_problems = []

        known_topics = [
            "Arrays & Hashing", "Two Pointers", "Sliding Window", "Stack",
            "Binary Search", "Linked List", "Trees", "Heap / Priority Queue",
            "Backtracking", "Tries", "Graphs", "Advanced Graphs",
            "1-D Dynamic Programming", "2-D Dynamic Programming",
            "Greedy", "Intervals", "Math & Geometry", "Bit Manipulation"
        ]
        
        # Process each app-table
        for table_idx, app_table in enumerate(app_tables):
            # Find the topic from the first <p> tag in this app-table
            # topic_element = app_table.find('p')
            # print("topic element", topic_element)
            # print("app_table", app_table)
            # topic = topic_element.get_text(strip=True) if topic_element else f"Topic_{table_idx + 1}"
            topic = known_topics[table_idx]
            print(f"\nProcessing topic: {topic}")
            
            # Initialize list for this topic if not exists
            if topic not in problems_by_topic:
                problems_by_topic[topic] = []
            
            # Find all table rows within this app-table
            rows = app_table.find_all('tr')
            
            for row in rows:
                # Look for links to LeetCode problems
                links = row.find_all('a', href=True)
                
                for link in links:
                    href = link.get('href', '')
                    
                    # Check if it's a LeetCode link
                    if 'leetcode.com/problems/' in href:
                        # Get the problem title (usually the link text)
                        title = link.get_text(strip=True)
                        
                        # If title is empty, try to find it in the same row
                        if not title:
                            # Look for problem name in other cells of the same row
                            cells = row.find_all(['td', 'th'])
                            for cell in cells:
                                text = cell.get_text(strip=True)
                                # Skip cells that are just numbers or difficulty levels
                                if text and not text.isdigit() and text not in ['Easy', 'Medium', 'Hard']:
                                    title = text
                                    break
                        
                        # Clean up the URL (ensure it's absolute)
                        if not href.startswith('http'):
                            href = 'https://leetcode.com' + href if href.startswith('/') else href
                        
                        if title:  # Only add if we found a title
                            problem = {
                                'title': title,
                                'url': href,
                                'topic': topic
                            }
                            problems_by_topic[topic].append(problem)
                            all_problems.append(problem)
                            print(f"  Found: {title}")
            
            print(f"  Total problems in {topic}: {len(problems_by_topic[topic])}")
        
        # Remove duplicates within each topic
        for topic in problems_by_topic:
            seen = set()
            unique_problems = []
            for problem in problems_by_topic[topic]:
                problem_key = (problem['title'], problem['url'])
                if problem_key not in seen:
                    seen.add(problem_key)
                    unique_problems.append({
                        'title': problem['title'],
                        'url': problem['url']
                    })
            problems_by_topic[topic] = unique_problems
        
        # Print summary
        print("\n" + "="*50)
        print("SUMMARY")
        print("="*50)
        total_problems = sum(len(problems) for problems in problems_by_topic.values())
        print(f"Total topics found: {len(problems_by_topic)}")
        print(f"Total unique problems: {total_problems}")
        
        for topic, problems in problems_by_topic.items():
            print(f"  {topic}: {len(problems)} problems")
        
        return problems_by_topic, all_problems
        
    finally:
        driver.quit()

def save_to_json_grouped(problems_by_topic, filename='neetcode_problems_grouped.json'):
    """Save the problems grouped by topic to a JSON file"""
    with open(filename, 'w', encoding='utf-8') as f:
        json.dump(problems_by_topic, f, indent=2, ensure_ascii=False)
    print(f"\nSaved grouped problems to {filename}")

def save_to_json_flat(all_problems, filename='neetcode_problems_flat.json'):
    """Save all problems as a flat list to a JSON file"""
    # Remove duplicates from flat list
    seen = set()
    unique_problems = []
    for problem in all_problems:
        problem_key = (problem['title'], problem['url'])
        if problem_key not in seen:
            seen.add(problem_key)
            unique_problems.append({
                'title': problem['title'],
                'url': problem['url'],
                'topic': problem['topic']
            })
    
    with open(filename, 'w', encoding='utf-8') as f:
        json.dump(unique_problems, f, indent=2, ensure_ascii=False)
    print(f"Saved flat list of problems to {filename}")

def save_to_markdown(problems_by_topic, filename='neetcode_problems.md'):
    """Save the problems to a Markdown file for easy reading"""
    with open(filename, 'w', encoding='utf-8') as f:
        f.write("# NeetCode 150 Problems\n\n")
        
        total_problems = sum(len(problems) for problems in problems_by_topic.values())
        f.write(f"Total problems: {total_problems}\n\n")
        
        f.write("## Table of Contents\n\n")
        for i, topic in enumerate(problems_by_topic.keys(), 1):
            f.write(f"{i}. [{topic}](#{topic.lower().replace(' ', '-')})\n")
        f.write("\n---\n\n")
        
        for topic, problems in problems_by_topic.items():
            f.write(f"## {topic}\n\n")
            f.write(f"**{len(problems)} problems**\n\n")
            
            for i, problem in enumerate(problems, 1):
                f.write(f"{i}. [{problem['title']}]({problem['url']})\n")
            f.write("\n---\n\n")
    
    print(f"Saved markdown file to {filename}")

# Alternative approach using requests and BeautifulSoup only
def scrape_neetcode_static():
    """
    Alternative static scraping approach using just requests and BeautifulSoup
    This will only work if the content is not loaded via JavaScript
    """
    import requests
    
    url = "https://neetcode.io/practice?tab=neetcode150"
    headers = {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36'
    }
    
    response = requests.get(url, headers=headers)
    soup = BeautifulSoup(response.content, 'html.parser')
    
    app_tables = soup.find_all('app-table')
    problems_by_topic = {}
    
    for table_idx, app_table in enumerate(app_tables):
        # Find topic
        topic_element = app_table.find('p')
        topic = topic_element.get_text(strip=True) if topic_element else f"Topic_{table_idx + 1}"
        
        if topic not in problems_by_topic:
            problems_by_topic[topic] = []
        
        # Look for all links to LeetCode
        leetcode_links = app_table.find_all('a', href=lambda x: x and 'leetcode.com/problems/' in x)
        
        for link in leetcode_links:
            title = link.get_text(strip=True)
            url = link.get('href', '')
            
            if not url.startswith('http'):
                url = 'https://leetcode.com' + url if url.startswith('/') else url
            
            if title:
                problems_by_topic[topic].append({
                    'title': title,
                    'url': url
                })
    
    return problems_by_topic

if __name__ == "__main__":
    # Main execution
    print("Starting NeetCode scraper with topic grouping...")
    print("="*50)
    
    try:
        # Try the Selenium approach (recommended for JavaScript-heavy sites)
        problems_by_topic, all_problems = scrape_neetcode_problems()
        
        if problems_by_topic:
            # Save to JSON files (both grouped and flat)
            save_to_json_grouped(problems_by_topic)
            save_to_json_flat(all_problems)
            
            # Also save as Markdown for easy reading
            save_to_markdown(problems_by_topic)
            
            # Print first few problems from each topic as preview
            print("\n" + "="*50)
            print("PREVIEW OF PROBLEMS BY TOPIC")
            print("="*50)
            
            for topic, problems in list(problems_by_topic.items())[:3]:  # Show first 3 topics
                print(f"\n{topic} (first 3 problems):")
                for i, problem in enumerate(problems[:3], 1):
                    print(f"  {i}. {problem['title']}")
                    print(f"     {problem['url']}")
                if len(problems) > 3:
                    print(f"  ... and {len(problems) - 3} more problems")
                    
        else:
            print("No problems found. The website structure might have changed.")
            
    except Exception as e:
        print(f"Error with Selenium approach: {e}")
        print("\nTrying static approach...")
        
        # Fallback to static approach
        try:
            problems_by_topic = scrape_neetcode_static()
            if problems_by_topic:
                save_to_json_grouped(problems_by_topic)
                print(f"Found problems in {len(problems_by_topic)} topics using static approach")
            else:
                print("No problems found with static approach either.")
        except Exception as e2:
            print(f"Static approach also failed: {e2}")
            print("\nThe website might require manual inspection or different scraping strategy.")